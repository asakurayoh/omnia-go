package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func removeRole(t *testing.T, client *laraveltest.Client, admin *models.User) {
	t.Helper()

	if err := model.Update(client.Context(), admin, db.Values{"super_admin": false}); err != nil {
		t.Fatal(err)
	}
}

func TestGuestsReturnToTheAdminPageTheyWanted(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	client.Get("/admin").AssertRedirect("/admin/sign-in")
	client.Get("/admin/profile?from=email").AssertRedirect("/admin/sign-in")
	askForCode(client, admin.Email)

	enterCode(client, lastCode(t, emails)).
		AssertRedirect("/admin/profile?from=email").
		AssertInertia("Profiles/Show")
}

func TestAccountsWithoutTheRoleSignInAsAnotherAccount(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	member := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	visitor := client.ActingAs(&member)
	visitor.Get("/admin").AssertRedirect("/admin/sign-in").AssertOK().AssertValid()

	askForCode(visitor, admin.Email)
	enterCode(visitor, lastCode(t, emails)).AssertRedirect("/admin").AssertAuthenticatedAs(&admin)
}

func TestLosingTheRoleClosesTheAdminAtOnce(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	askForCode(client, admin.Email)
	enterCode(client, lastCode(t, emails))
	client.Get("/admin").AssertOK()

	removeRole(t, client, &admin)

	client.Get("/admin").AssertRedirect("/admin/sign-in")
	client.Get("/admin/profile").AssertRedirect("/admin/sign-in")
}

func TestTheHomePageOfTheAdmin(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	client.ActingAs(&admin).Get("/admin").
		AssertOK().
		AssertInertia("Homes/Show").
		AssertTitle("Atrium · Omnia").
		AssertProp("address", "http://example.com/admin").
		AssertProp("email", admin.Email).
		AssertProp("role", "super_admin")
}

func TestSignedInPagesShareTheAccount(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	signedIn := client.NewBrowser().ActingAs(&admin)
	enter(t, signedIn, ownedSpace(t, client, "vinyl", "marie@example.com"))

	pages := []string{
		"/admin", "/admin/spaces", "/admin/spaces/create", "/admin/profile",
		"/spaces/vinyl", "/spaces/vinyl/profile", "/spaces/vinyl/settings",
	}
	for _, page := range pages {
		signedIn.Get(page).AssertOK().AssertProp("account", map[string]string{"name": admin.Name, "email": admin.Email})
	}
}

func TestSignInPagesHoldNoAccount(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	member := client.Create(factories.User)
	ownedSpace(t, client, "vinyl", "marie@example.com")

	for _, visitor := range []*laraveltest.Client{client.NewBrowser(), client.NewBrowser().ActingAs(&member)} {
		for _, place := range []string{"/admin", "/spaces/vinyl"} {
			visitor.Get(place).AssertInertia("SignInCodes/Create").AssertPropMissing("account")
			askForCodeAt(visitor, place, "marie@example.com").
				AssertInertia("Sessions/Create").
				AssertPropMissing("account")
		}
	}
	emails.AssertSentTimes[mails.SignInCode](2)
}

func TestSuperAdminsSkipTheSignInPages(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	client.ActingAs(&admin).Get("/admin/sign-in").AssertRedirect("/admin")
	client.ActingAs(&admin).Get("/admin/sign-in/code").AssertRedirect("/admin")
}

func TestSigningOutEndsTheSession(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	askForCode(client, admin.Email)
	enterCode(client, lastCode(t, emails)).AssertAuthenticatedAs(&admin)

	// The browser can't show the encrypted pages again once the history is cleared.
	client.Get("/admin/profile").AssertSee(`"encryptHistory":true`)
	client.Post("/admin/sign-out", url.Values{}).
		AssertRedirect("/admin/sign-in").
		AssertGuest().
		AssertSee(`"clearHistory":true`)

	client.Get("/admin").AssertRedirect("/admin/sign-in")
}

func TestTheAdminAnswersOnlyOnTheMainDomain(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	acme := newSpace("acme", admin.Email)
	acme.Access = models.SubdomainSpace
	spaceWith(t, client, acme)

	for _, path := range []string{"/admin", "/admin/profile", "/admin/sign-in", "/admin/sign-in/code"} {
		client.Get("http://acme.example.com" + path).AssertNotFound()
		client.ActingAs(&admin).Get("http://other.test" + path).AssertNotFound()
	}
	client.Post("http://other.test/admin/sign-in", url.Values{"email": {admin.Email}}).AssertNotFound()
	client.Post("http://other.test/admin/sign-out", nil).AssertNotFound()
	client.Post("http://acme.example.com/admin/sign-in", url.Values{"email": {admin.Email}}).AssertNotFound()

	client.Get("http://EXAMPLE.com:8000/admin/sign-in").AssertOK()
}

func TestTheAdminAnswersOnTheRemoteAddressOnlyLocally(t *testing.T) {
	remote := "https://my-computer.example.ts.net"

	for env, status := range map[string]int{"local": 200, "testing": 404} {
		t.Run(env, func(t *testing.T) {
			client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": env, "REMOTE_URL": remote}))

			client.Get(remote + "/admin/sign-in").AssertStatus(status)
			client.Get("/admin/sign-in").AssertOK()
		})
	}
}
