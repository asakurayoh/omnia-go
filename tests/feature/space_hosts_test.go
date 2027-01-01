package feature_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/actions"
	"app/bootstrap"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

const (
	subdomainAddress = "http://acme.example.com"
	domainAddress    = "http://collection-acme.test"
)

func subdomainSpace(t *testing.T, client *laraveltest.Client, shortName, owner string) models.Space {
	t.Helper()
	details := newSpace(shortName, owner)
	details.Access = models.SubdomainSpace

	return spaceWith(t, client, details)
}

func domainSpace(t *testing.T, client *laraveltest.Client, shortName, domain, owner string) models.Space {
	t.Helper()
	details := newSpace(shortName, owner)
	details.Access, details.Domain = models.DomainSpace, domain

	return spaceWith(t, client, details)
}

func inEnvironment(t *testing.T, environment string) *laraveltest.Client {
	t.Helper()

	return tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": environment, "APP_DEBUG": "false"}))
}

func TestOwnersUseTheirSpaceAtTheRootOfItsHost(t *testing.T) {
	for access, address := range map[string]string{"subdomain": subdomainAddress, "domain": domainAddress} {
		t.Run(access, func(t *testing.T) {
			client := tests.New(t)
			emails := mailtest.New(client)
			admin := client.Create(factories.User.State(factories.SuperAdmin))
			createSpaceWith(client.NewBrowser().ActingAs(&admin), "Acme Club", "acme", "marie@example.com", access, "collection-acme.test").
				AssertRedirect("/admin/spaces").
				AssertValid()
			completeSetup(t, client, "acme")
			owner := findUser(t, client, "marie@example.com")
			emails.AssertQueued(func(_ mails.SpaceCreated, email mail.QueuedEmail) bool {
				return email.HasTo(owner.Email) && strings.Contains(email.HTML, `href="`+address+`"`)
			})

			client.Get(address+"/profile?from=email").
				AssertRedirect("/sign-in").
				AssertInertia("SignInCodes/Create").
				AssertProp("place", map[string]any{"name": "Acme Club", "path": "", "isSpace": true})
			askForCodeAt(client, address, owner.Email).AssertRedirect("/sign-in/code").AssertInertia("Sessions/Create")
			enterCodeAt(client, address, lastCode(t, emails)).
				AssertRedirect("/profile?from=email").
				AssertAuthenticatedAs(&owner).
				AssertInertia("Profiles/Show").
				AssertProp("role", "owner")
			client.Get(address+"/").
				AssertInertia("Homes/Show").
				AssertTitle("Acme Club · Omnia").
				AssertProp("address", address).
				AssertProp("email", owner.Email)
			client.Get(address + "/sign-in").AssertRedirect("/")
			client.Get(address + "/settings").AssertOK().AssertInertia("Settings/Edit")

			client.Post(address+"/sign-out", nil).
				AssertRedirect("/sign-in").
				AssertGuest().
				AssertSee(`"clearHistory":true`)
			client.Get(address + "/").AssertRedirect("/sign-in")
			askForCodeAt(client, address, owner.Email)
			enterCodeAt(client, address, lastCode(t, emails)).AssertRedirect("/")
		})
	}
}

func TestEachSpaceAnswersAtItsAddressOnly(t *testing.T) {
	for _, environment := range []string{"testing", "production"} {
		t.Run(environment, func(t *testing.T) {
			client := inEnvironment(t, environment)
			admin := client.Create(factories.User.State(factories.SuperAdmin))
			vinyl := ownedSpace(t, client, "vinyl", "marie@example.com")
			acme := subdomainSpace(t, client, "acme", "marie@example.com")
			stamps := domainSpace(t, client, "stamps", "stamps.test", "marie@example.com")
			visitors := []*laraveltest.Client{client, client.NewBrowser().ActingAs(&admin)}

			for _, space := range []models.Space{vinyl, acme, stamps} {
				address := space.Address(client.Context())
				visitors[0].Get(address + "/sign-in").AssertOK().AssertInertia("SignInCodes/Create")
				browser := client.NewBrowser().ActingAs(&admin)
				enter(t, browser, space)
				browser.Get(address + "/").AssertOK().AssertInertia("Homes/Show")
			}

			wrong := []string{
				"http://example.com/spaces/acme", "http://example.com/spaces/stamps",
				"http://vinyl.example.com", "http://stamps.example.com", "http://vinyl.test", "http://acme.test",
				"http://a.acme.example.com", "http://www.stamps.test",
				subdomainAddress + "/spaces/vinyl", subdomainAddress + "/spaces/acme", subdomainAddress + "/spaces/stamps",
				"http://stamps.test/spaces/vinyl", "http://stamps.test/spaces/acme", "http://stamps.test/spaces/stamps",
			}
			for _, address := range wrong {
				for _, visitor := range visitors {
					visitor.Get(address + "/").AssertNotFound()
					assertNoSpaceAt(visitor, address)
				}
			}
			assertNoSpaceAt(visitors[1], "http://example.com")
		})
	}
}

func TestTheMainDomainKeepsItsPagesToItself(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	subdomainSpace(t, client, "acme", "marie@example.com")
	domainSpace(t, client, "stamps", "collection-acme.test", "marie@example.com")
	signedIn := client.ActingAs(&admin)

	for _, path := range []string{"/_components", "/admin", "/admin/spaces", "/admin/spaces/create", "/admin/sign-in", "/api/version"} {
		signedIn.Get("http://example.com" + path).AssertStatus(signedIn.Get(path).Status)
		for _, address := range []string{subdomainAddress, domainAddress} {
			signedIn.Get(address + path).AssertNotFound()
		}
	}
	client.Get("/").AssertInertia("Welcome")
}

func TestAnUnknownHostIsNotFoundOnEveryPath(t *testing.T) {
	for _, environment := range []string{"local", "testing", "production"} {
		t.Run(environment, func(t *testing.T) {
			client := inEnvironment(t, environment)
			ownedSpace(t, client, "vinyl", "marie@example.com")

			for _, host := range []string{"other.test", "unknown.example.com", "example.com.other.test", "notexample.com", "127.0.0.1"} {
				for _, path := range []string{"/", "/admin", "/spaces/vinyl", "/sign-in", "/favicon.svg", "/api/version", "/unknown"} {
					res := client.Get("http://" + host + path).AssertNotFound()
					if len(res.Header["Set-Cookie"]) > 0 {
						t.Errorf("%s%s starts a session", host, path)
					}
				}
				client.Post("http://"+host+"/admin/sign-in", url.Values{"email": {"marie@example.com"}}).AssertNotFound()
				// The checks of a server often reach it by another host.
				client.Get("http://" + host + "/up").AssertOK()
			}
			client.Get("/").AssertOK().AssertInertia("Welcome")
			client.Get("/favicon.svg").AssertOK()
			client.Get("/api/version").AssertOK()
		})
	}
}

func TestHostsIgnoreCasePortAndTrailingDot(t *testing.T) {
	client := inEnvironment(t, "production")
	subdomainSpace(t, client, "acme", "marie@example.com")
	domainSpace(t, client, "stamps", "stamps.test", "marie@example.com")

	for _, host := range []string{"EXAMPLE.com", "example.com:8443", "example.com.", "Example.Com.:8443"} {
		client.Get("http://" + host + "/").AssertOK().AssertInertia("Welcome")
	}
	for _, host := range []string{"ACME.example.com", "acme.example.com:8443", "acme.example.com.", "Stamps.Test.:8443"} {
		client.Get("http://" + host + "/sign-in").AssertOK().AssertInertia("SignInCodes/Create")
	}
}

func TestTheRemoteAddressHasNoSubdomains(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local", "REMOTE_URL": "https://my-computer.example.ts.net"}))
	subdomainSpace(t, client, "acme", "marie@example.com")

	client.Get("https://my-computer.example.ts.net/").AssertOK().AssertInertia("Welcome")
	client.Get("https://my-computer.example.ts.net/sign-in").AssertNotFound()
	client.Get("https://my-computer.example.ts.net/spaces/acme/sign-in").AssertNotFound()
	client.Get("https://acme.my-computer.example.ts.net/sign-in").AssertNotFound()
}

func TestTheMainDomainIsRecognizedWithoutAQuery(t *testing.T) {
	queries := 0
	options := bootstrap.Options()
	options.QueryListener = func(context.Context, db.ExecutedQuery) { queries++ }
	client := tests.Boot(t, options)
	queries = 0

	client.Get("/api/version").AssertOK()

	if queries > 0 {
		t.Errorf("the request made %d queries", queries)
	}
}

func TestAddressesKeepTheSchemeAndThePortOfTheApplication(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_URL": "https://example.com:8443"}))

	for want, space := range map[string]models.Space{
		"https://example.com:8443/spaces/vinyl": ownedSpace(t, client, "vinyl", "marie@example.com"),
		"https://acme.example.com:8443":         subdomainSpace(t, client, "acme", "marie@example.com"),
		"https://stamps.test:8443":              domainSpace(t, client, "stamps", "stamps.test", "marie@example.com"),
	} {
		if got := space.Address(client.Context()); got != want {
			t.Errorf("the address of %s is %s, want %s", space.Name, got, want)
		}
	}
}

// Each browser of these tests stands for one host: unlike a real one, the test
// client sends its cookies to every host.
func TestEachHostHasItsOwnSession(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	subdomainSpace(t, client, "acme", admin.Email)
	domainSpace(t, client, "stamps", "collection-acme.test", admin.Email)
	places := []string{"http://example.com/admin", subdomainAddress, domainAddress}

	browsers := map[string]*laraveltest.Client{}
	for _, place := range places {
		browsers[place] = client.NewBrowser()
		askForCodeAt(browsers[place], place, admin.Email)
		enterCodeAt(browsers[place], place, lastCode(t, emails)).AssertAuthenticatedAs(&admin)
	}

	for i, place := range places {
		browsers[place].Post(place+"/sign-out", nil).AssertGuest()
		browsers[place].Get(place + "/profile").AssertRedirectContains("/sign-in")
		for _, other := range places[i+1:] {
			browsers[other].Get(other + "/profile").AssertOK().AssertInertia("Profiles/Show")
		}
	}
}

func TestASessionReplayedOnAnotherHostIsEnded(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	ownedSpace(t, client, "vinyl", admin.Email)
	subdomainSpace(t, client, "acme", admin.Email)
	domainSpace(t, client, "stamps", "collection-acme.test", admin.Email)
	places := []string{"http://example.com/spaces/vinyl", subdomainAddress, domainAddress}

	for _, from := range places {
		for _, to := range places {
			if from == to {
				continue
			}
			thief := client.NewBrowser()
			askForCodeAt(thief, from, admin.Email)
			enterCodeAt(thief, from, lastCode(t, emails)).AssertAuthenticatedAs(&admin)

			thief.Get(to + "/profile").AssertRedirectContains("/sign-in").AssertGuest()
			thief.Get(from + "/profile").AssertGuest()
			client.Travel(3 * time.Minute)
		}
	}
}

func TestANewSpaceOnTheSameHostInheritsNoSession(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	old := subdomainSpace(t, client, "acme", "marie@example.com")
	askForCodeAt(client, subdomainAddress, "marie@example.com")
	enterCodeAt(client, subdomainAddress, lastCode(t, emails)).AssertRedirect("/")
	if err := actions.DeleteSpace(client.Context(), old); err != nil {
		t.Fatal(err)
	}
	client.Get(subdomainAddress + "/").AssertNotFound()

	subdomainSpace(t, client, "acme", "marie@example.com")

	client.Get(subdomainAddress + "/").AssertRedirect("/sign-in").AssertGuest()
}

func TestCookiesBelongToOneHost(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SESSION_DOMAIN": ".example.com"}))
	subdomainSpace(t, client, "acme", "marie@example.com")

	for _, address := range []string{"http://example.com/admin/sign-in", subdomainAddress + "/sign-in"} {
		cookies := client.Get(address).Header["Set-Cookie"]
		if len(cookies) != 2 {
			t.Errorf("%s sets %d cookies, want those of the session and of its CSRF token", address, len(cookies))
		}
		for _, cookie := range cookies {
			if strings.Contains(strings.ToLower(cookie), "domain=") {
				t.Errorf("%s shares a cookie with other hosts: %s", address, cookie)
			}
		}
	}
}

func TestASiblingSubdomainCannotForgeARequest(t *testing.T) {
	client := tests.New(t)
	subdomainSpace(t, client, "acme", "marie@example.com")

	for _, address := range []string{"http://example.com/admin", subdomainAddress} {
		forged := client.NewBrowser().WithHeader("Sec-Fetch-Site", "same-site")
		forged.Post(address+"/sign-out", nil).AssertStatus(http.StatusForbidden)
	}
}

func TestSuperAdminsGetNoCodeForTheSpaceOfAnother(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	subdomainSpace(t, client, "acme", "marie@example.com")
	ownedSpace(t, client, "vinyl", "marie@example.com")
	subdomainSpace(t, client, "stamps", admin.Email)

	for _, address := range []string{subdomainAddress, "/spaces/vinyl"} {
		askForCodeAt(client, address, admin.Email).AssertInertia("Sessions/Create").AssertValid()
	}
	emails.AssertNotSent[mails.SignInCode]()

	askForCodeAt(client, "http://stamps.example.com", admin.Email)
	enterCodeAt(client, "http://stamps.example.com", lastCode(t, emails)).
		AssertAuthenticatedAs(&admin).
		AssertProp("role", "owner")
}

// A code can outlive the ownership of its account.
func TestTheCodeOfAFormerOwnerIsRefused(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	space := ownedSpace(t, client, "vinyl", admin.Email)
	other := client.Create(factories.User)
	askForCodeAt(client, "/spaces/vinyl", admin.Email)

	updateSpace(t, client, &space, db.Values{"owner_id": other.ID})

	enterCodeAt(client, "/spaces/vinyl", lastCode(t, emails)).AssertInvalidMessage("code", codeRefused).AssertGuest()
}

func TestStrangersStayOutOfTheHostOfASpace(t *testing.T) {
	client := tests.New(t)
	space := subdomainSpace(t, client, "acme", "marie@example.com")
	ownedSpace(t, client, "cameras", "sam@example.com")
	stranger := actingAs(t, client, "sam@example.com")

	for _, page := range []string{"/", "/profile", "/settings"} {
		stranger.Get(subdomainAddress + page).AssertRedirect("/sign-in")
	}
	deleteFromSettings(stranger, space, "acme").AssertRedirect("/sign-in")

	assertKept(client, space)
}

func TestDeletingTheSpaceOfAHostLeadsToTheMainDomain(t *testing.T) {
	for access, address := range map[string]string{"subdomain": subdomainAddress, "domain": domainAddress} {
		for email, destination := range map[string]string{
			"marie@example.com": "http://example.com/",
			"admin@example.com": "http://example.com/admin/spaces",
		} {
			t.Run(access+" "+email, func(t *testing.T) {
				client := tests.New(t)
				emails := mailtest.New(client)
				admin := createSuperAdmin(client, "admin@example.com")
				details := newSpace("acme", "marie@example.com")
				details.Access, details.Domain = models.SpaceAccess(access), "collection-acme.test"
				space := spaceWith(t, client, details)
				if email == admin.Email {
					client.Get(signInLink(t, client.NewBrowser().ActingAs(&admin), space)).AssertRedirect("/")
				} else {
					askForCodeAt(client, address, email)
					enterCodeAt(client, address, lastCode(t, emails)).AssertRedirect("/")
				}

				deleteFromSettings(client, space, "Acme").
					AssertRedirect("/settings").
					AssertInvalidMessage("name", wrongName)
				assertKept(client, space)
				res := deleteFromSettings(client.WithHeader("X-Inertia", "true"), space, "acme")

				res.AssertStatus(http.StatusConflict).AssertGuest()
				if got := res.Header.Get("X-Inertia-Location"); got != destination {
					t.Errorf("the deletion leads to %q, want %q", got, destination)
				}
				assertDeleted(client, space)
				client.Get(address + "/").AssertNotFound()

				createSpaceWith(actingAs(t, client, "admin@example.com"), "New", "acme", "sam@example.com", access, "collection-acme.test").
					AssertValid()
				client.NewBrowser().Get(address+"/sign-in").AssertOK().AssertProp("place.name", "New")
			})
		}
	}
}

func TestDomainsAreStoredForTheirAccessOnly(t *testing.T) {
	client := superAdmin(t)

	createSpaceWith(client, "Stamps", "stamps", "marie@example.com", "domain", "  Stamps.Example.ORG ").AssertValid()
	createSpaceWith(client, "Coins", "coins", "marie@example.com", "domain", "xn--pices-dsa.example.org").AssertValid()
	createSpaceWith(client, "Acme", "acme", "marie@example.com", "subdomain", "acme.test").AssertValid()
	createSpaceWith(client, "Vinyl", "vinyl", "marie@example.com", "internal", "not a domain").AssertValid()

	client.AssertDatabaseHas("spaces", db.Values{"tenant_id": "stamps", "access": "domain", "domain": "stamps.example.org"})
	client.AssertDatabaseHas("spaces", db.Values{"tenant_id": "coins", "domain": "xn--pices-dsa.example.org"})
	client.AssertDatabaseHas("spaces", db.Values{"tenant_id": "acme", "access": "subdomain", "domain": nil})
	client.AssertDatabaseHas("spaces", db.Values{"tenant_id": "vinyl", "access": "internal", "domain": nil})
}

func TestTheAccessAndTheDomainAreValidated(t *testing.T) {
	const (
		malformed = "Entrez seulement un domaine, comme collection.example.com, sans https://, port ni chemin."
		ours      = "Ce domaine appartient à ce site. Choisissez-en un autre, ou l’accès Sous-domaine."
	)
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local", "REMOTE_URL": "https://my-computer.example.ts.net"}))
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	client = client.ActingAs(&admin)
	label := strings.Repeat("a", 63)

	messages := map[string]string{
		"":                                "Entrez un domaine.",
		strings.Repeat(label+".", 4):      "Utilisez au plus 253 caractères.",
		"pièces.example.org":              "Entrez la forme de ce domaine qui commence par xn--, sans accents ni autres lettres spéciales.",
		"example.com":                     ours,
		"EXAMPLE.com":                     ours,
		"acme.example.com":                ours,
		"a.b.example.com":                 ours,
		"My-Computer.example.ts.net":      ours,
		"a" + label + ".org":              malformed,
		"https://stamps.example.org/":     malformed,
		"stamps.example.org/collection":   malformed,
		"stamps.example.org:8443":         malformed,
		"stamps example.org":              malformed,
		"*.example.org":                   malformed,
		"stamps":                          malformed,
		"localhost":                       malformed,
		"192.0.2.1":                       malformed,
		"[2001:db8::1]":                   malformed,
		"2001:db8::1":                     malformed,
		".example.org":                    malformed,
		"stamps..org":                     malformed,
		"stamps.example.org.":             malformed,
		"-stamps.example.org":             malformed,
		"stamps-.example.org":             malformed,
		"my_stamps.example.org":           malformed,
		"marie@example.org":               malformed,
		"stamps.example.org\nexample.org": malformed,
	}
	for domain, message := range messages {
		createSpaceWith(client, "Stamps", "stamps", "marie@example.com", "domain", domain).
			AssertRedirect("/admin/spaces/create").
			AssertInvalidMessage("domain", message)
	}
	createSpaceWith(client, "Stamps", "stamps", "marie@example.com", "", "").AssertInvalidMessage("access", "Choisissez un accès.")
	for _, access := range []string{"public", "Internal", "internal,domain"} {
		createSpaceWith(client, "Stamps", "stamps", "marie@example.com", access, "").
			AssertInvalidMessage("access", "Choisissez l’un de ces accès.")
	}
	for _, reserved := range models.ReservedNames {
		createSpaceWith(client, "Stamps", reserved, "marie@example.com", "subdomain", "").AssertInvalid("short_name")
	}

	assertNothingCreated(client)
}

func TestDomainsAreUnique(t *testing.T) {
	client := superAdmin(t)
	createSpaceWith(client, "Stamps", "stamps", "marie@example.com", "domain", "stamps.test").AssertValid()

	createSpaceWith(client, "Other", "other", "sam@example.com", "domain", "STAMPS.test").
		AssertInvalidMessage("domain", "Un autre espace utilise déjà ce domaine.")

	err := actions.CreateSpace(client.Context(), actions.NewSpace{
		Name: "Other", ShortName: "other", Access: models.DomainSpace, Domain: "stamps.test", OwnerEmail: "sam@example.com", Language: models.French,
	})
	if !errors.Is(err, actions.ErrDomainTaken) {
		t.Errorf("the second creation returned %v, want %v", err, actions.ErrDomainTaken)
	}
	client.AssertDatabaseCount("tenants", 1)
	client.AssertDatabaseCount("spaces", 1)
	client.AssertDatabaseMissing("users", db.Values{"email": "sam@example.com"})
}

// Another request can take the domain between the validation and the creation.
func TestADomainTakenMeanwhileIsAFieldError(t *testing.T) {
	options := bootstrap.Options()
	options.Listeners = append(options.Listeners, laravel.ListenAtDispatch(
		func(ctx context.Context, event tenancy.TenantCreated) error {
			if event.Tenant.ID == "first" {
				return nil
			}

			return actions.CreateSpace(ctx, actions.NewSpace{
				Name: "First", ShortName: "first", Access: models.DomainSpace, Domain: "stamps.test", OwnerEmail: "sam@example.com", Language: models.French,
			})
		},
	))
	client := tests.Boot(t, options)
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	createSpaceWith(client.ActingAs(&admin), "Second", "second", "marie@example.com", "domain", "stamps.test").
		AssertRedirect("/admin/spaces/create").
		AssertInvalidMessage("domain", "Un autre espace utilise déjà ce domaine.")

	assertNothingCreated(client)
}
