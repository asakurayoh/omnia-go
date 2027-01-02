package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// openSpace sends the form of the admin that opens a space. The client has the
// session of the main domain: the link that it gets needs another browser.
func openSpace(client *laraveltest.Client, space models.Space) *webtest.Response {
	return client.WithoutRedirects().Post(adminPath(space)+"/sign-in-links", nil)
}

func signInLink(t *testing.T, client *laraveltest.Client, space models.Space) string {
	t.Helper()
	// An internal space opens on the host of the request.
	address := space.Path()
	if space.Access != models.InternalSpace {
		address = strings.ToLower(space.Address(client.Context()))
	}
	link := openSpace(client, space).AssertStatus(http.StatusFound).Header.Get("Location")
	if !strings.HasPrefix(link, address+"/sign-in/link?") {
		t.Fatalf("the admin leads to %q, want a sign-in link of %s", link, space.TenantID)
	}

	return link
}

// enter opens the space from the admin, in the same browser.
func enter(t *testing.T, client *laraveltest.Client, space models.Space) {
	t.Helper()

	client.Get(signInLink(t, client, space)).AssertInertia("Homes/Show")
}

// acmeOpenedBy creates the space acme, and a browser signed in to the admin.
func acmeOpenedBy(t *testing.T, client *laraveltest.Client) (models.Space, models.User, *laraveltest.Client) {
	t.Helper()
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	return subdomainSpace(t, client, "acme", "marie@example.com"), admin, client.NewBrowser().ActingAs(&admin)
}

func assertKeepsTheLinkPrivate(t *testing.T, res *webtest.Response) {
	t.Helper()
	res.AssertHeader("Cache-Control", "no-store").AssertHeader("Referrer-Policy", "no-referrer")
	if res.Body != "" {
		t.Errorf("the redirect has a body: %s", res.Body)
	}
}

// assertLinkRefused follows the link in a new browser.
func assertLinkRefused(client *laraveltest.Client, link string) {
	client.NewBrowser().Get(link).
		AssertRedirect("/sign-in").
		AssertGuest().
		AssertInertia("SignInCodes/Create").
		AssertValid()
}

func TestSuperAdminsOpenASpaceOnItsHostAlreadySignedIn(t *testing.T) {
	for _, environment := range []string{"testing", "production"} {
		for _, appURL := range []string{"http://example.com", "https://Example.com:8443"} {
			for _, access := range []string{"subdomain", "domain"} {
				t.Run(strings.Join([]string{environment, appURL, access}, " "), func(t *testing.T) {
					client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": environment, "APP_DEBUG": "false", "APP_URL": appURL}))
					admin := client.Create(factories.User.State(factories.SuperAdmin))
					details := newSpace("acme", "marie@example.com")
					details.Access, details.Domain = models.SpaceAccess(access), "collection-acme.test"
					space := spaceWith(t, client, details)

					opened := openSpace(client.NewBrowser().ActingAs(&admin), space)
					assertKeepsTheLinkPrivate(t, opened)
					link := signInLink(t, client.NewBrowser().ActingAs(&admin), space)

					browser := client.NewBrowser()
					arrival := browser.WithoutRedirects().Get(link).AssertStatus(http.StatusFound).AssertHeader("Location", "/")
					assertKeepsTheLinkPrivate(t, arrival)
					browser.Get(space.Address(client.Context()) + "/").
						AssertOK().
						AssertAuthenticatedAs(&admin).
						AssertInertia("Homes/Show").
						AssertSee(`"clearHistory":true`).
						AssertDontSee("signature=")
					browser.Get(space.Address(client.Context())+"/profile").AssertOK().AssertProp("role", "super_admin")
				})
			}
		}
	}
}

// The host of the request can have another form than that of the address, and a
// proxy can hide its scheme.
func TestALinkIsCheckedAgainstTheAddressOfTheSpace(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production", "APP_URL": "https://example.com:8443"}))
	space, admin, signedIn := acmeOpenedBy(t, client)

	for _, root := range []string{"http://acme.example.com", "https://ACME.example.com:8443", "https://acme.example.com.:8443"} {
		_, path, _ := strings.Cut(signInLink(t, signedIn, space), ":8443")
		client.NewBrowser().Get(root + path).AssertRedirect("/").AssertAuthenticatedAs(&admin)
	}
}

func TestAnInternalSpaceOpensOnTheHostOfTheRequest(t *testing.T) {
	remote := "https://my-computer.example.ts.net"
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local", "REMOTE_URL": remote}))
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	space := ownedSpace(t, client, "vinyl", "marie@example.com")
	signedIn := client.NewBrowser().ActingAs(&admin)

	for _, host := range []string{"http://example.com", remote} {
		opened := signedIn.WithoutRedirects().Post(host+adminPath(space)+"/sign-in-links", nil)
		assertKeepsTheLinkPrivate(t, opened)
		link := opened.Header.Get("Location")
		if !strings.HasPrefix(link, "/spaces/vinyl/sign-in/link?") {
			t.Fatalf("the admin leads to %q", link)
		}

		browser := client.NewBrowser()
		browser.Get(host + link).
			AssertRedirect("/spaces/vinyl").
			AssertAuthenticatedAs(&admin)
		browser.Get(host+"/spaces/vinyl/profile").AssertOK().AssertProp("role", "super_admin")
	}
}

func TestTheListOfSpacesHoldsNoLink(t *testing.T) {
	client := tests.New(t)
	_, _, signedIn := acmeOpenedBy(t, client)
	domainSpace(t, client, "stamps", "stamps.test", "marie@example.com")

	signedIn.Get("/admin/spaces").AssertOK().AssertDontSee("signature").AssertDontSee("sign-in/link")

	client.AssertDatabaseEmpty("sign_in_links")
}

func TestALinkExpiresAfterTenSeconds(t *testing.T) {
	// The expiry counts in whole seconds: the tenth one is accepted until its end.
	for wait, accepted := range map[time.Duration]bool{
		9 * time.Second: true, 10 * time.Second: true, 11 * time.Second: false, 12 * time.Second: false,
	} {
		t.Run(wait.String(), func(t *testing.T) {
			client := tests.New(t).FreezeSecond()
			space, admin, signedIn := acmeOpenedBy(t, client)
			link := signInLink(t, signedIn, space)

			client.Travel(wait)

			if !accepted {
				assertLinkRefused(client, link)
				return
			}
			client.Get(link).AssertRedirect("/").AssertAuthenticatedAs(&admin)
		})
	}
}

func TestExpiredLinksAreForgotten(t *testing.T) {
	client := tests.New(t)
	space, _, signedIn := acmeOpenedBy(t, client)
	signInLink(t, signedIn, space)
	client.Travel(time.Minute)

	signInLink(t, signedIn, space)

	client.AssertDatabaseCount("sign_in_links", 1)
}

func TestALinkWorksOnce(t *testing.T) {
	client := tests.New(t)
	space, admin, signedIn := acmeOpenedBy(t, client)
	link := signInLink(t, signedIn, space)
	client.Get(link).AssertRedirect("/").AssertAuthenticatedAs(&admin)

	if err := cache.Flush(client.Context()); err != nil {
		t.Fatal(err)
	}

	assertLinkRefused(client, link)
	// The browser that used it is still signed in.
	client.Get(link).AssertAuthenticatedAs(&admin).AssertInertia("Homes/Show")
}

func TestAnAlteredLinkIsRefused(t *testing.T) {
	client := tests.New(t)
	space, admin, signedIn := acmeOpenedBy(t, client)
	link := signInLink(t, signedIn, space)
	other, err := url.Parse(signInLink(t, signedIn, space))
	if err != nil {
		t.Fatal(err)
	}

	with := func(name, value string) string {
		address, err := url.Parse(link)
		if err != nil {
			t.Fatal(err)
		}
		query := address.Query()
		query.Set(name, value)
		if value == "" {
			query.Del(name)
		}
		address.RawQuery = query.Encode()

		return address.String()
	}
	for _, altered := range []string{
		with("link", other.Query().Get("link")), with("link", "abc"), with("link", ""),
		with("expires", fmt.Sprint(client.Now().Add(time.Hour).Unix())), with("expires", ""),
		with("signature", other.Query().Get("signature")), with("signature", strings.Repeat("0", 64)),
		with("signature", "é"), with("signature", ""), with("more", "1"),
		link + "&link=" + other.Query().Get("link"), link + "&signature=" + other.Query().Get("signature"),
		subdomainAddress + "/sign-in/link",
	} {
		assertLinkRefused(client, altered)
	}
	client.NewBrowser().Get(strings.Replace(link, "/sign-in/link", "/sign-in/links", 1)).AssertNotFound()

	client.Get(link).AssertRedirect("/").AssertAuthenticatedAs(&admin)
}

func TestALinkWorksOnTheHostOfItsSpaceOnly(t *testing.T) {
	client := tests.New(t)
	space, admin, signedIn := acmeOpenedBy(t, client)
	domainSpace(t, client, "stamps", "stamps.test", "marie@example.com")
	ownedSpace(t, client, "vinyl", "marie@example.com")
	link := signInLink(t, signedIn, space)
	path := strings.TrimPrefix(link, subdomainAddress)

	assertLinkRefused(client, "http://stamps.test"+path)
	client.NewBrowser().Get("http://example.com/spaces/vinyl" + path).AssertRedirect("/spaces/vinyl/sign-in").AssertGuest()
	for _, address := range []string{"http://example.com", "http://example.com/admin", "http://example.com/spaces/acme"} {
		client.NewBrowser().Get(address + path).AssertNotFound()
	}

	client.Get(link).AssertRedirect("/").AssertAuthenticatedAs(&admin)
}

func TestTheLinkOfADeletedSpaceDoesNotOpenANewOneOnItsHost(t *testing.T) {
	client := tests.New(t)
	space, admin, signedIn := acmeOpenedBy(t, client)
	link := signInLink(t, signedIn, space)
	if err := actions.DeleteSpace(client.Context(), space); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseEmpty("sign_in_links")
	client.Get(link).AssertNotFound()

	subdomainSpace(t, client, "acme", "marie@example.com")
	assertLinkRefused(client, link)

	// Even if the row had outlived its space.
	address, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	newer := subdomainSpace(t, client, "other", "marie@example.com")
	signIn, err := model.Query[models.AdminSignIn]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	err = db.Table("sign_in_links").Insert(client.Context(), db.Values{
		"id": address.Query().Get("link"), "space_id": newer.ID, "user_id": admin.ID, "admin_sign_in_id": signIn.ID,
		"expires_at": client.Now().Add(time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	assertLinkRefused(client, link)
}

func TestTheRoleIsCheckedAgainWhenTheLinkIsUsed(t *testing.T) {
	for _, owner := range []string{"marie@example.com", "admin@example.com"} {
		t.Run("space of "+owner, func(t *testing.T) {
			client := tests.New(t)
			admin := createSuperAdmin(client, "admin@example.com")
			space := subdomainSpace(t, client, "acme", owner)
			link := signInLink(t, client.NewBrowser().ActingAs(&admin), space)

			removeRole(t, client, &admin)

			assertLinkRefused(client, link)
		})
	}
}

func TestTheLinkOfADeletedAccountIsRefused(t *testing.T) {
	client := tests.New(t)
	space, admin, signedIn := acmeOpenedBy(t, client)
	link := signInLink(t, signedIn, space)

	if err := model.Delete(client.Context(), &admin); err != nil {
		t.Fatal(err)
	}

	assertLinkRefused(client, link)
}

func TestOnlySuperAdminsGetALink(t *testing.T) {
	client := tests.New(t)
	space, _, signedIn := acmeOpenedBy(t, client)
	internal := ownedSpace(t, client, "vinyl", "marie@example.com")
	stranger := client.Create(factories.User)

	for _, visitor := range []*laraveltest.Client{
		client.NewBrowser(), actingAs(t, client, "marie@example.com"), client.NewBrowser().ActingAs(&stranger),
	} {
		for _, space := range []models.Space{space, internal} {
			openSpace(visitor, space).AssertHeader("Location", "/admin/sign-in")
		}
	}
	for _, address := range []string{subdomainAddress, subdomainAddress + "/admin", "http://example.com/spaces/acme", "http://example.com/spaces/vinyl"} {
		signedIn.Post(fmt.Sprintf("%s/spaces/%d/sign-in-links", address, space.ID), nil).AssertNotFound()
	}
	signedIn.Post("/admin/spaces/0/sign-in-links", nil).AssertNotFound()
	signedIn.Get(adminPath(space) + "/sign-in-links").AssertStatus(http.StatusMethodNotAllowed)

	client.AssertDatabaseEmpty("sign_in_links")
}

func TestARefusedLinkLeavesTheSessionAsItIs(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	subdomainSpace(t, client, "acme", "marie@example.com")
	owner := findUser(t, client, "marie@example.com")
	askForCodeAt(client, subdomainAddress, owner.Email)
	enterCodeAt(client, subdomainAddress, lastCode(t, emails))
	before := client.Get(subdomainAddress + "/").Request.Session()

	after := client.Get(subdomainAddress + "/sign-in/link?link=1&expires=9999999999&signature=00").
		AssertAuthenticatedAs(&owner).
		AssertInertia("Homes/Show").
		AssertDontSee("clearHistory").
		Request.Session()

	if after.ID() != before.ID() || after.Token() != before.Token() {
		t.Error("the session changed")
	}
}

func TestALinkReplacesTheAccountSignedInThere(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	space, admin, signedIn := acmeOpenedBy(t, client)
	client.Get(subdomainAddress + "/profile")
	askForCodeAt(client, subdomainAddress, "marie@example.com")
	enterCodeAt(client, subdomainAddress, lastCode(t, emails)).AssertRedirect("/profile")
	before := client.Get(subdomainAddress + "/").Request.Session().ID()
	copied, _ := client.Cookie("laravel_session")

	after := client.Get(signInLink(t, signedIn, space)).
		AssertRedirect("/").
		AssertAuthenticatedAs(&admin).
		AssertSee(`"clearHistory":true`).
		Request.Session().ID()

	if after == before {
		t.Error("the session kept its ID")
	}
	old := client.NewBrowser()
	old.SetCookie("laravel_session", copied)
	old.Get(subdomainAddress + "/profile").AssertRedirect("/sign-in").AssertGuest()
}

func TestTheSessionOfALinkWorksOnItsHostOnly(t *testing.T) {
	client := tests.New(t)
	space, _, signedIn := acmeOpenedBy(t, client)
	domainSpace(t, client, "stamps", "collection-acme.test", "marie@example.com")

	for _, elsewhere := range []string{"http://example.com/admin", domainAddress} {
		thief := client.NewBrowser()
		thief.Get(signInLink(t, signedIn, space)).AssertAuthenticated()

		thief.Get(elsewhere + "/profile").AssertRedirectContains("/sign-in").AssertGuest()
	}
}

func TestSigningOutOfASpaceOpenedFromTheAdminLeadsBackThere(t *testing.T) {
	remote := "https://my-computer.example.ts.net"
	for name, test := range map[string]struct {
		access       models.SpaceAccess
		owner        string
		root, leaves string
	}{
		"internal":               {models.InternalSpace, "marie@example.com", "http://example.com/spaces/acme", "/admin"},
		"internal, other device": {models.InternalSpace, "marie@example.com", remote + "/spaces/acme", "/admin"},
		"subdomain":              {models.SubdomainSpace, "marie@example.com", subdomainAddress, "http://example.com/admin"},
		"domain":                 {models.DomainSpace, "marie@example.com", domainAddress, "http://example.com/admin"},
		"their own space":        {models.SubdomainSpace, "admin@example.com", subdomainAddress, "http://example.com/admin"},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local", "REMOTE_URL": remote}))
			emails := mailtest.New(client)
			admin := createSuperAdmin(client, "admin@example.com")
			details := newSpace("acme", test.owner)
			details.Access, details.Domain = test.access, "collection-acme.test"
			space := spaceWith(t, client, details)
			askForCode(client, admin.Email)
			enterCode(client, lastCode(t, emails)).AssertRedirect("/admin")
			tab, link := client.NewBrowser(), signInLink(t, client, space)
			if strings.HasPrefix(link, "/") {
				link = strings.TrimSuffix(test.root, space.Path()) + link
			}
			tab.Get(link).AssertAuthenticatedAs(&admin)

			res := tab.WithoutRedirects().WithHeader("X-Inertia", "true").Post(test.root+"/sign-out", nil).AssertGuest()

			res.AssertStatus(http.StatusConflict).AssertHeader("X-Inertia-Location", test.leaves)
			tab.Get(test.root + "/profile").AssertRedirectContains("/sign-in")
			client.Get("/admin").AssertOK().AssertAuthenticatedAs(&admin)
		})
	}
}

func signInToAdmin(t *testing.T, client *laraveltest.Client, emails *mailtest.Fake, admin models.User) *laraveltest.Client {
	t.Helper()
	browser := client.NewBrowser()
	askForCode(browser, admin.Email)
	enterCode(browser, lastCode(t, emails)).AssertAuthenticatedAs(&admin)

	return browser
}

func TestSigningOutOfTheAdminClosesTheSpacesOpenedFromThere(t *testing.T) {
	for name, test := range map[string]struct {
		access      models.SpaceAccess
		owner       string
		root, admin string
	}{
		"internal":        {models.InternalSpace, "marie@example.com", "/spaces/acme", "/admin"},
		"subdomain":       {models.SubdomainSpace, "marie@example.com", subdomainAddress, "http://example.com/admin"},
		"domain":          {models.DomainSpace, "marie@example.com", domainAddress, "http://example.com/admin"},
		"their own space": {models.SubdomainSpace, "admin@example.com", subdomainAddress, "http://example.com/admin"},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			emails := mailtest.New(client)
			admin := createSuperAdmin(client, "admin@example.com")
			details := newSpace("acme", test.owner)
			details.Access, details.Domain = test.access, "collection-acme.test"
			space := spaceWith(t, client, details)
			browser := signInToAdmin(t, client, emails, admin)
			tabs := []*laraveltest.Client{client.NewBrowser(), client.NewBrowser(), client.NewBrowser()}
			for _, tab := range tabs {
				tab.Get(signInLink(t, browser, space)).AssertAuthenticatedAs(&admin)
			}
			unused := signInLink(t, browser, space)

			browser.Post("/admin/sign-out", nil).AssertGuest()

			tabs[0].WithoutRedirects().Get(test.root+"/profile").AssertHeader("Location", test.admin).AssertGuest()
			tabs[0].Get(test.root + "/profile").AssertRedirectContains("/sign-in").AssertSee(`"clearHistory":true`)
			tabs[1].WithoutRedirects().WithHeader("X-Inertia", "true").Put(test.root+"/profile", url.Values{"name": {"Changed"}}).
				AssertStatus(http.StatusConflict).
				AssertHeader("X-Inertia-Location", test.admin)
			client.AssertDatabaseMissing("users", db.Values{"name": "Changed"})
			tabs[2].Get(test.root + "/sign-in").AssertOK().AssertGuest()
			client.NewBrowser().Get(unused).AssertRedirectContains("/sign-in").AssertGuest()
		})
	}
}

func TestSigningOutOfTheAdminLeavesTheOtherSignIns(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := createSuperAdmin(client, "admin@example.com")
	space := subdomainSpace(t, client, "acme", admin.Email)
	here, elsewhere := signInToAdmin(t, client, emails, admin), signInToAdmin(t, client, emails, admin)
	opened, withCode := client.NewBrowser(), client.NewBrowser()
	opened.Get(signInLink(t, elsewhere, space)).AssertAuthenticatedAs(&admin)
	askForCodeAt(withCode, subdomainAddress, admin.Email)
	enterCodeAt(withCode, subdomainAddress, lastCode(t, emails)).AssertAuthenticatedAs(&admin)

	here.Post("/admin/sign-out", nil).AssertGuest()

	for _, browser := range []*laraveltest.Client{opened, withCode} {
		browser.Get(subdomainAddress + "/profile").AssertOK().AssertAuthenticatedAs(&admin)
	}
	elsewhere.Get("/admin").AssertOK().AssertAuthenticatedAs(&admin)
}

// The internal spaces share a session, which a later opening takes over.
func TestANewSignInToTheAdminReopensOnlyWhatItOpens(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := createSuperAdmin(client, "admin@example.com")
	vinyl := ownedSpace(t, client, "vinyl", "marie@example.com")
	stamps := ownedSpace(t, client, "stamps", "marie@example.com")
	browser, tab := signInToAdmin(t, client, emails, admin), client.NewBrowser()
	tab.Get(signInLink(t, browser, vinyl)).AssertAuthenticatedAs(&admin)
	browser.Post("/admin/sign-out", nil)

	tab.Get(signInLink(t, signInToAdmin(t, client, emails, admin), stamps)).AssertAuthenticatedAs(&admin)

	tab.Get("/spaces/stamps/profile").AssertOK()
	tab.Get("/spaces/vinyl/profile").AssertRedirect("/spaces/vinyl/sign-in")
}

func TestSigningOutOfASpaceEnteredWithACodeLeadsToItsSignInPage(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := createSuperAdmin(client, "admin@example.com")
	subdomainSpace(t, client, "acme", admin.Email)
	askForCodeAt(client, subdomainAddress, admin.Email)
	enterCodeAt(client, subdomainAddress, lastCode(t, emails)).AssertAuthenticatedAs(&admin)

	client.Post(subdomainAddress+"/sign-out", nil).AssertRedirect("/sign-in").AssertGuest()
}

// Browsers that don't send Sec-Fetch-Site need the token of the page, which is
// stale once the session changed in another tab.
func TestAStaleFormLeadsToTheAdminRatherThanToAnError(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	space, admin, _ := acmeOpenedBy(t, client)
	askForCode(client, admin.Email)
	enterCode(client, lastCode(t, emails))
	token := client.Get("/admin/spaces").Request.Session().Token()
	old := client.WithHeader("Sec-Fetch-Site", "")
	open := func(token string) *webtest.Response {
		return old.WithoutRedirects().Post(adminPath(space)+"/sign-in-links", url.Values{"_token": {token}})
	}

	client.Get("/admin/spaces").AssertProp("csrfToken", token)
	if link := open(token).Header.Get("Location"); !strings.HasPrefix(link, subdomainAddress+"/sign-in/link?") {
		t.Errorf("the token of the page leads to %q", link)
	}
	open("stale").AssertHeader("Location", "/admin/spaces")
	client.Post("/admin/sign-out", nil)
	old.Post(adminPath(space)+"/sign-in-links", url.Values{"_token": {token}}).AssertInertia("SignInCodes/Create")

	// Every other form keeps its error.
	old.Post("/admin/sign-out", nil).AssertStatus(http.StatusForbidden)
}
