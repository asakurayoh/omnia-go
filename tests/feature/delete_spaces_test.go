package feature_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"testing"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/bootstrap"
	"app/database/factories"
	"app/models"
	"app/tests"
)

const wrongShortName = "Saisissez le texte exactement comme il est affiché."

func adminPath(space models.Space) string {
	return fmt.Sprintf("/admin/spaces/%d", space.ID)
}

// submitDeletion spoofs the method, as the test client sends no form with DELETE.
func submitDeletion(client *laraveltest.Client, from, path string, id int64, shortName string) *webtest.Response {
	return client.From(from).Post(path, url.Values{
		"_method":    {"DELETE"},
		"id":         {strconv.FormatInt(id, 10)},
		"short_name": {shortName},
	})
}

func deleteFromAdmin(client *laraveltest.Client, space models.Space, shortName string) *webtest.Response {
	return submitDeletion(client, "/admin/spaces", adminPath(space), space.ID, shortName)
}

func deleteFromSettings(client *laraveltest.Client, space models.Space, shortName string) *webtest.Response {
	address := space.Address(client.Context())

	return submitDeletion(client, address+"/settings", address+"/", space.ID, shortName)
}

// sendCodes stores a sign-in code for each email at the sign-in page of the place.
func sendCodes(client *laraveltest.Client, path string, emails ...string) {
	for _, email := range emails {
		askForCodeAt(client.NewBrowser(), path, email)
	}
}

func assertDeleted(client *laraveltest.Client, space models.Space) {
	client.AssertDatabaseMissing("tenants", db.Values{"id": space.TenantID})
	client.AssertDatabaseMissing("spaces", db.Values{"id": space.ID})
	client.AssertDatabaseMissing("sign_in_codes", db.Values{"place": fmt.Sprintf("space:%d", space.ID)})
}

func assertKept(client *laraveltest.Client, space models.Space) {
	client.AssertDatabaseHas("tenants", db.Values{"id": space.TenantID})
	client.AssertDatabaseHas("spaces", db.Values{"id": space.ID})
}

func TestTheSettingsPageOfASpace(t *testing.T) {
	client := tests.New(t)
	ownedSpace(t, client, "vinyl", "marie@example.com")

	actingAs(t, client, "marie@example.com").Get("/spaces/vinyl/settings").
		AssertOK().
		AssertInertia("Settings/Edit").
		AssertTitle("Paramètres · Omnia").
		AssertProp("shortName", "vinyl")
}

func TestOwnersDeleteTheirSpaceAndStaySignedIn(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	space := ownedSpace(t, client, "vinyl", "marie@example.com")
	stamps := ownedSpace(t, client, "stamps", "marie@example.com")
	cameras := ownedSpace(t, client, "cameras", "sam@example.com")
	sendCodes(client, space.Path(), "marie@example.com", "nobody@example.com")
	sendCodes(client, stamps.Path(), "nobody@example.com")
	owner := findUser(t, client, "marie@example.com")
	askForCodeAt(client, stamps.Path(), owner.Email)
	enterCodeAt(client, stamps.Path(), lastCode(t, emails)).AssertAuthenticatedAs(&owner)

	deleteFromSettings(client, space, "vinyl").
		AssertStatus(200).
		AssertInertia("Welcome").
		AssertFlash("toast", "The space was deleted.").
		AssertSee(`"clearHistory":true`)

	client.Get(stamps.Path()).AssertOK().AssertInertia("Homes/Show")
	assertDeleted(client, space)
	assertKept(client, stamps)
	assertKept(client, cameras)
	client.AssertDatabaseCount("sign_in_codes", 1)
	client.AssertDatabaseCount("users", 2)
	client.Get("/spaces/vinyl").AssertNotFound()
}

func TestOwnersKeepTheirAccountWithoutASpace(t *testing.T) {
	client := tests.New(t)
	space := ownedSpace(t, client, "vinyl", "marie@example.com")

	deleteFromSettings(actingAs(t, client, "marie@example.com"), space, "  vinyl ").AssertValid()

	assertDeleted(client, space)
	client.AssertDatabaseHas("users", db.Values{"email": "marie@example.com"})
}

func TestSuperAdminsDeleteSpacesFromTheList(t *testing.T) {
	client := superAdmin(t)
	vinyl := ownedSpace(t, client, "vinyl", "marie@example.com")
	cameras := ownedSpace(t, client, "cameras", "sam@example.com")

	deleteFromAdmin(client, vinyl, "vinyl").
		AssertRedirect("/admin/spaces").
		AssertInertia("Spaces/Index").
		AssertFlash("toast", "The space was deleted.").
		AssertSee(`"clearHistory":true`)

	assertDeleted(client, vinyl)
	assertKept(client, cameras)
	client.AssertDatabaseCount("users", 3)
}

func TestSuperAdminsCannotDeleteTheSpaceOfAnotherFromInside(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	for _, space := range []models.Space{
		ownedSpace(t, client, "vinyl", "marie@example.com"), subdomainSpace(t, client, "acme", "marie@example.com"),
	} {
		browser := client.NewBrowser().ActingAs(&admin)
		enter(t, browser, space)
		browser.Get(space.Address(client.Context())+"/settings").AssertProp("id", space.ID).AssertProp("canDelete", false)

		deleteFromSettings(browser, space, space.TenantID).AssertStatus(403)

		assertKept(client, space)
	}
}

func TestASuperAdminDeletesTheirOwnSpaceLikeAnyOwner(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.SuperAdmin))
	space := ownedSpace(t, client, "vinyl", admin.Email)
	owner := client.ActingAs(&admin)
	owner.Get("/spaces/vinyl/settings").AssertProp("canDelete", true)

	deleteFromSettings(owner, space, "vinyl").
		AssertRedirect("/").
		AssertInertia("Welcome").
		AssertFlash("toast", "The space was deleted.")

	assertDeleted(client, space)
}

func TestASpaceIsDeletedOnlyWithItsExactShortName(t *testing.T) {
	client := superAdmin(t)
	details := newSpace("vinyl", "marie@example.com")
	details.Name = "Vinyl Club"
	space := spaceWith(t, client, details)
	owner := actingAs(t, client, "marie@example.com")

	for _, typed := range []string{"", "Vinyl", "viny", "Vinyl Club"} {
		deleteFromAdmin(client, space, typed).
			AssertRedirect("/admin/spaces").
			AssertInvalidMessage("short_name", wrongShortName)
		deleteFromSettings(owner, space, typed).
			AssertRedirect("/spaces/vinyl/settings").
			AssertInvalidMessage("short_name", wrongShortName)
	}

	assertKept(client, space)
}

func TestStrangersDeleteNoSpace(t *testing.T) {
	client := tests.New(t)
	space := ownedSpace(t, client, "vinyl", "marie@example.com")
	ownedSpace(t, client, "cameras", "sam@example.com")
	stranger := client.Create(factories.User)

	visitors := []*laraveltest.Client{
		client.NewBrowser(),
		actingAs(t, client, stranger.Email),
		actingAs(t, client, "sam@example.com"),
	}
	for _, visitor := range visitors {
		visitor.Get("/spaces/vinyl/settings").AssertRedirect("/spaces/vinyl/sign-in")
		deleteFromSettings(visitor, space, "vinyl").AssertRedirect("/spaces/vinyl/sign-in")
		deleteFromAdmin(visitor, space, "vinyl").AssertRedirect("/admin/sign-in")
	}
	deleteFromAdmin(actingAs(t, client, "marie@example.com"), space, "vinyl").AssertRedirect("/admin/sign-in")

	assertKept(client, space)
}

func TestTheDeletedShortNameIsFreeForAnotherSpace(t *testing.T) {
	client := superAdmin(t)
	old := ownedSpace(t, client, "vinyl", "marie@example.com")
	deleteFromAdmin(client, old, "vinyl").AssertValid()

	recreated := ownedSpace(t, client, "vinyl", "sam@example.com")

	// A page opened before the deletion still names the old space.
	deleteFromAdmin(client, old, "vinyl").AssertNotFound()
	submitDeletion(client, "/admin/spaces", "/admin/spaces/vinyl", old.ID, "vinyl").AssertNotFound()
	deleteFromSettings(actingAs(t, client, "sam@example.com"), old, "vinyl").AssertNotFound()
	assertKept(client, recreated)
	actingAs(t, client, "marie@example.com").Get("/spaces/vinyl").AssertRedirect("/spaces/vinyl/sign-in")
}

// A request can load the space before another one deletes it.
func TestDeletingASpaceTwiceLeavesTheNewerOne(t *testing.T) {
	client := tests.New(t)
	old := ownedSpace(t, client, "vinyl", "marie@example.com")
	if err := actions.DeleteSpace(client.Context(), old); err != nil {
		t.Fatal(err)
	}
	recreated := ownedSpace(t, client, "vinyl", "marie@example.com")

	err := actions.DeleteSpace(client.Context(), old)

	if _, missing := errors.AsType[*db.NotFoundError](err); !missing {
		t.Errorf("the second deletion returned %v, want a db.NotFoundError", err)
	}
	assertKept(client, recreated)
}

func TestAFailedDeletionUndoesEverything(t *testing.T) {
	// The package announces the deletion once the rows are gone, still in the transaction.
	options := bootstrap.Options()
	options.Listeners = append(slices.Clip(options.Listeners), laravel.ListenAtDispatch(
		func(context.Context, tenancy.TenantDeleted) error { return errors.New("the deletion fails") },
	))
	client := tests.Boot(t, options)
	mailtest.New(client)
	space := ownedSpace(t, client, "vinyl", "marie@example.com")
	sendCodes(client, space.Path(), "marie@example.com")

	if err := actions.DeleteSpace(client.Context(), space); err == nil {
		t.Fatal("the deletion succeeded")
	}

	assertKept(client, space)
	client.AssertDatabaseCount("sign_in_codes", 1)
}
