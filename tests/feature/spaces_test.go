package feature_test

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func superAdmin(t *testing.T) *laraveltest.Client {
	t.Helper()

	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	return client.ActingAs(&admin)
}

func createSuperAdmin(client *laraveltest.Client, email string) models.User {
	return client.Create(factories.User.State(factories.SuperAdmin), func(user *models.User) { user.Email = email })
}

func createSpace(client *laraveltest.Client, name, shortName, owner string) *webtest.Response {
	return createSpaceWith(client, name, shortName, owner, "internal", "")
}

func createSpaceWith(client *laraveltest.Client, name, shortName, owner, access, domain string) *webtest.Response {
	return client.From("/admin/spaces/create").Post("/admin/spaces", url.Values{
		"name":        {name},
		"short_name":  {shortName},
		"access":      {access},
		"domain":      {domain},
		"owner_email": {owner},
		"language":    {"fr"},
	})
}

func findUser(t *testing.T, client *laraveltest.Client, email string) models.User {
	t.Helper()

	user, err := model.Query[models.User]().WhereEq("email", email).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return user
}

// unnamable describes a space whose name the column refuses, after the tenant and
// the account are created.
func unnamable(shortName string) actions.NewSpace {
	details := newSpace(shortName, "sam@example.com")
	details.Name = strings.Repeat("a", 256)

	return details
}

func assertNothingCreated(client *laraveltest.Client) {
	client.AssertDatabaseEmpty("tenants")
	client.AssertDatabaseEmpty("spaces")
	client.AssertDatabaseCount("users", 1)
}

func TestTheAdminStartsWithNoSpaces(t *testing.T) {
	client := superAdmin(t)

	client.Get("/admin/spaces").
		AssertOK().
		AssertInertia("Spaces/Index").
		AssertProp("spaces", []any{})
	client.Get("/admin/spaces/create").
		AssertOK().
		AssertInertia("Spaces/Create").
		AssertTitle("Nouvel espace · Omnia").
		AssertProp("addresses", map[string]string{
			"internal":  "http://example.com/spaces/{name}",
			"subdomain": "http://{name}.example.com",
			"domain":    "http://{name}",
		})
}

func TestSpacesAreListedByName(t *testing.T) {
	client := superAdmin(t)
	createSpace(client, "Vinyl Club", "vinyl", "marie@example.com").AssertValid()
	createSpaceWith(client, "Stamp Society", "stamps", "marie@example.com", "domain", "stamps.example.org").AssertValid()
	createSpaceWith(client, "Camera Museum", "cameras", "sam@example.com", "subdomain", "").AssertValid()

	ids, err := model.Query[models.Space]().OrderBy("name").Pluck[int64](client.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/admin/spaces").AssertProp("spaces", []map[string]any{
		{"id": ids[0], "name": "Camera Museum", "shortName": "cameras", "access": "subdomain", "address": "http://cameras.example.com", "owner": "sam@example.com"},
		{"id": ids[1], "name": "Stamp Society", "shortName": "stamps", "access": "domain", "address": "http://stamps.example.org", "owner": "marie@example.com"},
		{"id": ids[2], "name": "Vinyl Club", "shortName": "vinyl", "access": "internal", "address": "http://example.com/spaces/vinyl", "owner": "marie@example.com"},
	})
}

func TestCreatingASpaceCreatesTheAccountOfItsOwner(t *testing.T) {
	client := superAdmin(t)

	createSpace(client, "  Vinyl Club ", " Vinyl ", " Marie@Example.com ").
		AssertRedirect("/admin/spaces").
		AssertInertia("Spaces/Index").
		AssertFlash("toast", "The space was created.")

	owner := findUser(t, client, "marie@example.com")
	if owner.SuperAdmin {
		t.Error("the owner is a super admin")
	}
	client.AssertDatabaseHas("tenants", db.Values{"id": "vinyl"})
	client.AssertDatabaseHas("spaces", db.Values{
		"tenant_id": "vinyl",
		"name":      "Vinyl Club",
		"access":    "internal",
		"owner_id":  owner.ID,
	})
}

func TestOwnersGetTheAddressOfTheirNewSpace(t *testing.T) {
	client := superAdmin(t)
	emails := mailtest.New(client)

	createSpace(client, "<b>Vinyl</b>\r\nBcc: sam@example.com", "vinyl", " Marie@Example.com ").AssertValid()
	createSpace(client, "Stamp Society", "stamps", "marie@example.com").AssertValid()

	emails.AssertQueuedTimes[mails.SpaceCreated](2)
	emails.AssertQueued(func(_ mails.SpaceCreated, email mail.QueuedEmail) bool {
		// The plain text has ordinary spaces where the French has no-break ones.
		return email.HasTo("marie@example.com") &&
			len(email.To)+len(email.CC)+len(email.BCC) == 1 &&
			email.Subject == "Votre espace est prêt" &&
			strings.Contains(email.HTML, `>http://example.com/spaces/vinyl</a>`) &&
			strings.Contains(email.HTML, `href="http://example.com/spaces/vinyl"`) &&
			strings.Contains(email.Text, "Ouvrir votre espace: http://example.com/spaces/vinyl") &&
			strings.Contains(email.Text, "entrez cette adresse courriel : marie@example.com. Nous vous enverrons un code.") &&
			!strings.Contains(email.HTML+email.Text, "Vinyl")
	})
}

func TestTheOwnerGetsNoEmailWhenTheCreationFails(t *testing.T) {
	client := superAdmin(t)
	emails := mailtest.New(client)
	createSpace(client, "Vinyl Club", "vinyl", "marie@example.com").AssertValid()

	createSpace(client, "Other Club", "vinyl", "sam@example.com").AssertInvalid("short_name")
	if err := actions.CreateSpace(client.Context(), newSpace("vinyl", "sam@example.com")); err == nil {
		t.Error("the short name was taken twice")
	}
	if err := actions.CreateSpace(client.Context(), unnamable("cameras")); err == nil {
		t.Error("the long name was accepted")
	}
	err := db.Transaction(client.Context(), func(ctx context.Context) error {
		if err := actions.CreateSpace(ctx, newSpace("cameras", "sam@example.com")); err != nil {
			return err
		}

		return errors.New("the creation is undone")
	})
	if err == nil {
		t.Error("the transaction was committed")
	}

	emails.AssertQueuedTimes[mails.SpaceCreated](1)
}

func TestAnEmailThatCannotBeSentLeavesTheSpace(t *testing.T) {
	client := superAdmin(t)
	mailtest.New(client)

	// The form accepts this valid address, but the mailer refuses it.
	createSpace(client, "Vinyl Club", "vinyl", `"marie"@example.com`).AssertRedirect("/admin/spaces").AssertValid()

	client.AssertDatabaseHas("spaces", db.Values{"tenant_id": "vinyl"})
}

func TestExistingAccountsOwnSpacesAsTheyAre(t *testing.T) {
	client := superAdmin(t)
	member := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.SuperAdmin))

	createSpace(client, "Vinyl Club", "vinyl", member.Email).AssertValid()
	createSpace(client, "Stamp Society", "stamps", member.Email).AssertValid()
	createSpace(client, "Camera Museum", "cameras", admin.Email).AssertValid()

	client.AssertDatabaseCount("users", 3)
	client.AssertDatabaseCount("spaces", 3)
	for _, want := range []models.User{member, admin} {
		if got := findUser(t, client, want.Email); got.SuperAdmin != want.SuperAdmin || !got.UpdatedAt.Equal(want.UpdatedAt) {
			t.Errorf("the account %s changed: %+v", want.Email, got)
		}
	}
}

func TestSpaceFieldsAreValidated(t *testing.T) {
	const (
		malformed = "Utilisez des minuscules, des chiffres et des traits d’union simples, ailleurs qu’au début et à la fin."
		reserved  = "Ce nom court est réservé. Choisissez-en un autre."
	)
	client := superAdmin(t)

	createSpace(client, "", "", "").
		AssertRedirect("/admin/spaces/create").
		AssertInvalidMessage("name", "Entrez un nom.").
		AssertInvalidMessage("short_name", "Entrez un nom court.").
		AssertInvalid("owner_email")
	createSpace(client, strings.Repeat("é", 256), strings.Repeat("a", 64), "marie").
		AssertInvalidMessage("name", "Utilisez au plus 255 caractères.").
		AssertInvalidMessage("short_name", "Utilisez au plus 63 caractères.").
		AssertInvalid("owner_email")

	for _, shortName := range []string{"-vinyl", "vinyl-", "vi--nyl", "vinyl club", "vinyl_club", "vinyl.club", "é", "a/b"} {
		createSpace(client, "Vinyl Club", shortName, "marie@example.com").AssertInvalidMessage("short_name", malformed)
	}
	for _, shortName := range []string{"admin", "WWW", "api"} {
		createSpace(client, "Vinyl Club", shortName, "marie@example.com").AssertInvalidMessage("short_name", reserved)
	}

	assertNothingCreated(client)
}

func TestTheLongestNamesAreAccepted(t *testing.T) {
	client := superAdmin(t)

	createSpace(client, strings.Repeat("é", 255), strings.Repeat("a", 61)+"-9", "marie@example.com").AssertValid()

	client.AssertDatabaseCount("spaces", 1)
}

func TestShortNamesAreUnique(t *testing.T) {
	client := superAdmin(t)
	createSpace(client, "Vinyl Club", "vinyl", "marie@example.com").AssertValid()

	createSpace(client, "Other Club", "VINYL", "sam@example.com").
		AssertInvalidMessage("short_name", "Ce nom court est déjà utilisé. Choisissez-en un autre.").
		AssertSessionHas("_old_input.name", "Other Club")

	client.AssertDatabaseCount("spaces", 1)
	client.AssertDatabaseMissing("users", db.Values{"email": "sam@example.com"})
}

// A request can take the short name after another one passed validation.
func TestTakingAShortNameTwiceCreatesNothingMore(t *testing.T) {
	client := tests.New(t)
	ownedSpace(t, client, "vinyl", "marie@example.com")

	err := actions.CreateSpace(client.Context(), newSpace("vinyl", "sam@example.com"))

	if !errors.Is(err, actions.ErrShortNameTaken) {
		t.Errorf("the second creation returned %v, want %v", err, actions.ErrShortNameTaken)
	}
	client.AssertDatabaseCount("tenants", 1)
	client.AssertDatabaseCount("spaces", 1)
	client.AssertDatabaseCount("users", 1)
}

func TestAFailedCreationLeavesNothing(t *testing.T) {
	client := tests.New(t)

	err := actions.CreateSpace(client.Context(), unnamable("vinyl"))

	if err == nil {
		t.Fatal("the space was created")
	}
	client.AssertDatabaseEmpty("tenants")
	client.AssertDatabaseEmpty("users")
}

func TestAnAccountThatOwnsASpaceCannotBeDeleted(t *testing.T) {
	client := superAdmin(t)
	createSpace(client, "Vinyl Club", "vinyl", "marie@example.com").AssertValid()
	owner := findUser(t, client, "marie@example.com")

	err := db.Transaction(client.Context(), func(ctx context.Context) error {
		return model.Delete(ctx, &owner)
	})

	if err == nil {
		t.Error("the owner was deleted")
	}
	client.AssertDatabaseCount("spaces", 1)
}

func TestOnlySuperAdminsManageSpaces(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.User)

	for _, visitor := range []*laraveltest.Client{client, client.ActingAs(&member)} {
		visitor.Get("/admin").AssertRedirect("/admin/sign-in")
		visitor.Get("/admin/spaces").AssertRedirect("/admin/sign-in")
		visitor.Get("/admin/spaces/create").AssertRedirect("/admin/sign-in")
		createSpace(visitor, "Vinyl Club", "vinyl", "marie@example.com").AssertRedirect("/admin/sign-in")
	}

	assertNothingCreated(client)
}

func TestMigratingTheTenantsAfreshIsRefused(t *testing.T) {
	client := superAdmin(t)
	createSpace(client, "Vinyl Club", "vinyl", "marie@example.com").AssertValid()

	client.Command("tenants:migrate-fresh --force").AssertFailed()

	client.AssertDatabaseCount("spaces", 1)
}
