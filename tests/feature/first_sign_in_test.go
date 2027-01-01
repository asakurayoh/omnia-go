package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func answer(client *laraveltest.Client, place, name, language string) *webtest.Response {
	return client.From(place).Post(place+"/setup", url.Values{"name": {name}, "language": {language}})
}

func asked(name, language bool) map[string]bool {
	return map[string]bool{"name": name, "language": language}
}

// newAdmin puts the admin back to its state before anyone signed in.
func newAdmin(t *testing.T, client *laraveltest.Client) {
	t.Helper()

	_, err := model.Query[models.AdminSettings]().Update(client.Context(), db.Values{"language_confirmed": false})
	if err != nil {
		t.Fatal(err)
	}
}

func TestOwnersGiveTheirNameAndTheLanguageAtTheirFirstSignIn(t *testing.T) {
	for access, address := range map[models.SpaceAccess]string{
		models.InternalSpace:  "/spaces/vinyl",
		models.SubdomainSpace: "http://vinyl.example.com",
	} {
		t.Run(string(access), func(t *testing.T) {
			client := tests.New(t)
			emails := mailtest.New(client)
			details := newSpace("vinyl", "marie@example.com")
			details.Access = access
			untouchedSpace(t, client, details)

			client.Get(address + "/profile?from=email")
			askForCodeAt(client, address, "marie@example.com")
			// The questions come before the page that was asked for.
			enterCodeAt(client, address, lastCode(t, emails)).
				AssertInertia("Homes/Show").
				AssertProp("setup", asked(true, true))

			assertLanguage(answer(client, address, " Marie Tremblay ", "en"), "en").
				AssertInertia("Profiles/Show").
				AssertProp("name", "Marie Tremblay").
				AssertSee(`"clearHistory":true`)

			client.Get(address + "/sign-in").AssertInertia("Homes/Show").AssertPropMissing("setup")
			client.AssertDatabaseHas("users", db.Values{"email": "marie@example.com", "name": "Marie Tremblay"})
			client.AssertDatabaseHas("spaces", db.Values{"tenant_id": "vinyl", "language": "en", "language_confirmed": true})
			client.AssertDatabaseHas("admin_settings", db.Values{"language": "fr"})
		})
	}
}

func TestEveryOtherPageWaitsForTheFirstSignIn(t *testing.T) {
	client := tests.New(t)
	newAdmin(t, client)
	vinyl := untouchedSpace(t, client, newSpace("vinyl", "marie@example.com"))
	owner := actingAs(t, client, "marie@example.com")
	unnamed := client.Create(factories.User.State(factories.SuperAdmin).State(factories.Unnamed))
	admin := client.NewBrowser().ActingAs(&unnamed)

	for _, page := range []string{"/spaces", "/spaces/create", "/profile", "/settings"} {
		admin.Get("/admin"+page).AssertRedirect("/admin").AssertProp("setup", asked(true, true))
	}
	createSpace(admin, "Stamps", "stamps", "sam@example.com").AssertRedirect("/admin")
	admin.Put("/admin/settings", url.Values{"language": {"en"}}).AssertRedirect("/admin")
	admin.Put("/admin/profile", url.Values{"name": {"Sam"}}).AssertRedirect("/admin")

	for _, page := range []string{"/profile", "/settings"} {
		owner.Get("/spaces/vinyl"+page).AssertRedirect("/spaces/vinyl").AssertProp("setup", asked(true, true))
	}
	deleteFromSettings(owner, vinyl, vinyl.Name).AssertRedirect("/spaces/vinyl")
	owner.Put("/spaces/vinyl/settings", url.Values{"language": {"en"}}).AssertRedirect("/spaces/vinyl")

	client.AssertDatabaseCount("spaces", 1)
	client.AssertDatabaseHas("spaces", db.Values{"tenant_id": "vinyl", "language": "fr"})
	client.AssertDatabaseHas("admin_settings", db.Values{"language": "fr"})
	client.AssertDatabaseHas("users", db.Values{"id": unnamed.ID, "name": ""})

	owner.Post("/spaces/vinyl/sign-out", nil).AssertRedirect("/spaces/vinyl/sign-in").AssertGuest()
	admin.Post("/admin/sign-out", nil).AssertRedirect("/admin/sign-in").AssertGuest()
}

func TestOwnersWithANameOnlyChooseTheLanguageOfANewSpace(t *testing.T) {
	client := tests.New(t)
	ownedSpace(t, client, "vinyl", "marie@example.com")
	untouchedSpace(t, client, newSpace("stamps", "marie@example.com"))
	owner := actingAs(t, client, "marie@example.com")

	owner.Get("/spaces/vinyl").AssertPropMissing("setup")
	owner.Get("/spaces/stamps").AssertProp("setup", asked(false, true))
	answer(owner, "/spaces/stamps", "Someone else", "en").AssertRedirect("/spaces/stamps").AssertPropMissing("setup")

	client.AssertDatabaseHas("users", db.Values{"email": "marie@example.com", "name": "Marie Tremblay"})
	client.AssertDatabaseHas("spaces", db.Values{"tenant_id": "stamps", "language": "en"})
	client.AssertDatabaseHas("spaces", db.Values{"tenant_id": "vinyl", "language": "fr"})
}

func TestOnlyTheFirstSuperAdminChoosesTheLanguageOfTheAdmin(t *testing.T) {
	client := tests.New(t)
	newAdmin(t, client)
	first := client.Create(factories.User.State(factories.SuperAdmin).State(factories.Unnamed))
	second := client.Create(factories.User.State(factories.SuperAdmin).State(factories.Unnamed))
	firstBrowser, secondBrowser := client.NewBrowser().ActingAs(&first), client.NewBrowser().ActingAs(&second)

	firstBrowser.Get("/admin").AssertProp("setup", asked(true, true))
	assertLanguage(answer(firstBrowser, "/admin", "Marie", "en").AssertRedirect("/admin"), "en")
	actingAs(t, client, first.Email).Get("/admin").AssertPropMissing("setup")

	secondBrowser.Get("/admin").AssertProp("setup", asked(true, false))
	answer(secondBrowser, "/admin", "Sam", "fr").AssertRedirect("/admin")
	actingAs(t, client, second.Email).Get("/admin").AssertPropMissing("setup")

	client.AssertDatabaseHas("admin_settings", db.Values{"language": "en", "language_confirmed": true})
	client.AssertDatabaseHas("users", db.Values{"id": second.ID, "name": "Sam"})
}

func TestSuperAdminsLeaveTheLanguageToTheOwner(t *testing.T) {
	client := tests.New(t)
	untouchedSpace(t, client, newSpace("vinyl", "marie@example.com"))
	named := client.Create(factories.User.State(factories.SuperAdmin))
	unnamed := client.Create(factories.User.State(factories.SuperAdmin).State(factories.Unnamed))

	admin := client.NewBrowser().ActingAs(&named)
	admin.Get("/spaces/vinyl").AssertOK().AssertPropMissing("setup")
	admin.Put("/spaces/vinyl/settings", url.Values{"language": {"en"}}).AssertRedirect("/spaces/vinyl/settings")
	answer(admin, "/spaces/vinyl", "", "fr").AssertRedirect("/spaces/vinyl")

	other := client.NewBrowser().ActingAs(&unnamed)
	other.Get("/spaces/vinyl").AssertProp("setup", asked(true, false))
	answer(other, "/spaces/vinyl", "Sam", "fr").AssertRedirect("/spaces/vinyl")
	actingAs(t, client, unnamed.Email).Get("/spaces/vinyl").AssertPropMissing("setup")

	// The choice made in the settings is only preselected for the owner.
	assertLanguage(actingAs(t, client, "marie@example.com").Get("/spaces/vinyl"), "en").
		AssertProp("setup", asked(true, true))
}

func TestTheAnswersOfTheFirstSignInAreValidated(t *testing.T) {
	client := tests.New(t)
	untouchedSpace(t, client, newSpace("vinyl", "marie@example.com"))
	owner := actingAs(t, client, "marie@example.com")

	// In English in a French space: the page translates them to the language being chosen.
	answer(owner, "/spaces/vinyl", " ", "fr").AssertInvalidMessage("name", "Enter your name.")
	answer(owner, "/spaces/vinyl", strings.Repeat("m", 256), "fr").
		AssertInvalidMessage("name", "Use 255 characters or fewer.")
	answer(owner, "/spaces/vinyl", "Marie", "es").AssertInvalid("language")
	answer(owner, "/spaces/vinyl", "Marie", "").AssertInvalid("language")

	client.AssertDatabaseHas("users", db.Values{"email": "marie@example.com", "name": ""})
	client.AssertDatabaseHas("spaces", db.Values{"tenant_id": "vinyl", "language_confirmed": false})
}

func TestOnlyThoseWithAccessAnswer(t *testing.T) {
	client := tests.New(t)
	newAdmin(t, client)
	untouchedSpace(t, client, newSpace("vinyl", "marie@example.com"))
	member := client.Create(factories.User.State(factories.Unnamed))

	for _, visitor := range []*laraveltest.Client{client.NewBrowser(), client.NewBrowser().ActingAs(&member)} {
		for _, place := range []string{"/admin", "/spaces/vinyl"} {
			answer(visitor, place, "Sam", "en").AssertRedirect(place + "/sign-in")
		}
	}

	client.AssertDatabaseMissing("users", db.Values{"name": "Sam"})
	client.AssertDatabaseHas("spaces", db.Values{"tenant_id": "vinyl", "language": "fr", "language_confirmed": false})
	client.AssertDatabaseHas("admin_settings", db.Values{"language": "fr", "language_confirmed": false})
}

func TestPeopleChangeTheirNameOnTheirProfile(t *testing.T) {
	client := tests.New(t)
	ownedSpace(t, client, "vinyl", "marie@example.com")
	other := client.Create(factories.User)
	owner := actingAs(t, client, "marie@example.com")
	const profile = "/spaces/vinyl/profile"
	rename := func(name string) *webtest.Response {
		return owner.From(profile).Put(profile, url.Values{"name": {name}})
	}

	owner.Get(profile).AssertProp("name", "Marie Tremblay")
	rename(" ").AssertInvalidMessage("name", "Entrez votre nom.")
	rename(strings.Repeat("m", 256)).AssertInvalidMessage("name", "Utilisez au plus 255 caractères.")
	rename(" Marie Gagnon ").
		AssertRedirect(profile).
		AssertSee(`"clearHistory":true`)
	actingAs(t, client, "marie@example.com").Get(profile).
		AssertProp("name", "Marie Gagnon").
		AssertProp("account", map[string]string{"name": "Marie Gagnon", "email": "marie@example.com"})

	client.AssertDatabaseHas("users", db.Values{"id": other.ID, "name": other.Name})
	client.NewBrowser().Put(profile, url.Values{"name": {"Sam"}}).AssertRedirect("/spaces/vinyl/sign-in")
}
