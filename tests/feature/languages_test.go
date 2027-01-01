package feature_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io/fs"
	"maps"
	"net/url"
	"regexp"
	"slices"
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
	"app/lang"
	"app/mails"
	"app/models"
	"app/places"
	"app/tests"
)

func speak(t *testing.T, client *laraveltest.Client, place places.Place, language models.Language) {
	t.Helper()

	if _, err := actions.SetLanguage(client.Context(), place, language); err != nil {
		t.Fatal(err)
	}
}

// spaceIn creates a space of this access in the language, owned by marie@example.com.
func spaceIn(
	t *testing.T, client *laraveltest.Client, shortName string, access models.SpaceAccess, language models.Language,
) models.Space {
	t.Helper()

	details := newSpace(shortName, "marie@example.com")
	details.Access, details.Language = access, language

	return spaceWith(t, client, details)
}

func assertLanguage(response *webtest.Response, language string) *webtest.Response {
	return response.AssertProp("locale", language).AssertSee(`<html lang="` + language + `">`)
}

func TestTheWelcomePageAndTheAdminFollowTheLanguageOfTheAdmin(t *testing.T) {
	client := tests.New(t)
	spaceIn(t, client, "vinyl", models.InternalSpace, models.English)

	assertLanguage(client.Get("/"), "fr")
	assertLanguage(client.Get("/admin/sign-in"), "fr").AssertTitle("Se connecter · Omnia")
	assertLanguage(client.Get("/nothing").AssertNotFound(), "fr").AssertTitle("Page introuvable · Omnia")

	speak(t, client, places.Admin, models.English)

	assertLanguage(client.Get("/"), "en")
	assertLanguage(client.Get("/admin/sign-in"), "en").AssertTitle("Sign in · Omnia")
	assertLanguage(client.Get("/nothing").AssertNotFound(), "en").AssertTitle("Not Found · Omnia")
}

func TestASpaceFollowsItsOwnLanguage(t *testing.T) {
	addresses := map[models.SpaceAccess]string{
		models.InternalSpace:  "/spaces/vinyl",
		models.SubdomainSpace: "http://vinyl.example.com",
	}
	for access, address := range addresses {
		t.Run(string(access), func(t *testing.T) {
			client := tests.New(t)
			spaceIn(t, client, "vinyl", access, models.English)

			assertLanguage(client.Get(address+"/sign-in"), "en").AssertTitle("Sign in · Omnia")
			askForCodeAt(client, address, "").AssertInvalidMessage("email", "The email field is required.")
			assertLanguage(client.Get(address+"/nothing").AssertNotFound(), "en").AssertTitle("Not Found · Omnia")

			assertLanguage(client.Get("/admin/sign-in"), "fr")
			askForCode(client, "").AssertInvalidMessage("email", "Le champ courriel est obligatoire.")
		})
	}
}

func TestPagesOutsideInertiaAreTranslatedToo(t *testing.T) {
	client := tests.New(t)

	client.Post("/", nil).
		AssertStatus(405).
		AssertSee("Méthode non autorisée").
		AssertSee(`<html lang="fr">`)
}

func TestCreatingASpaceSetsItsLanguage(t *testing.T) {
	client := superAdmin(t)
	emails := mailtest.New(client)
	create := func(language string) *webtest.Response {
		return client.From("/admin/spaces/create").Post("/admin/spaces", url.Values{
			"name": {"Vinyl Club"}, "short_name": {"vinyl"}, "access": {"internal"},
			"owner_email": {"marie@example.com"}, "language": {language},
		})
	}

	create("").AssertInvalidMessage("language", "Le champ langue est obligatoire.")
	create("es").AssertInvalid("language")
	client.AssertDatabaseEmpty("spaces")

	create("en").AssertValid()

	client.AssertDatabaseHas("spaces", db.Values{"tenant_id": "vinyl", "language": "en"})
	emails.AssertQueued(func(_ mails.SpaceCreated, email mail.QueuedEmail) bool {
		return email.Subject == "Your space is ready" &&
			strings.Contains(email.Text, "You are the owner of a new space in Omnia. Here is its address:") &&
			strings.Contains(email.Text, "Open your space: http://example.com/spaces/vinyl")
	})
}

func TestTheSignInCodeIsInTheLanguageOfItsPlace(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	spaceIn(t, client, "vinyl", models.InternalSpace, models.English)

	askForCodeAt(client, "/spaces/vinyl", "marie@example.com").AssertValid()

	emails.AssertSent(func(_ mails.SignInCode, email *mail.Email) bool {
		return email.Subject == "Your sign-in code" &&
			strings.Contains(email.Text, "Enter this code on the sign-in page.")
	})
}

func TestTheLanguageOfASpaceChangesFromItsSettings(t *testing.T) {
	client := tests.New(t)
	vinyl := spaceIn(t, client, "vinyl", models.InternalSpace, models.French)
	spaceIn(t, client, "cameras", models.InternalSpace, models.French)
	owner := findUser(t, client, "marie@example.com")
	client = client.ActingAs(&owner)
	const settings = "/spaces/vinyl/settings"
	choose := func(language string) *webtest.Response {
		return client.From(settings).Put(settings, url.Values{"language": {language}})
	}

	choose("es").AssertInvalid("language")
	choose("").AssertInvalid("language")
	choose("fr").AssertRedirect(settings).AssertDontSee(`"clearHistory":true`)
	assertLanguage(choose("en").AssertRedirect(settings), "en").
		AssertTitle("Settings · Omnia").
		AssertInertia("Settings/Edit").
		AssertProp("id", vinyl.ID).
		AssertSee(`"clearHistory":true`)

	client.AssertDatabaseHas("spaces", db.Values{"tenant_id": "vinyl", "language": "en"})
	client.AssertDatabaseHas("spaces", db.Values{"tenant_id": "cameras", "language": "fr"})
	client.AssertDatabaseHas("admin_settings", db.Values{"language": "fr"})
}

func TestTheLanguageOfTheAdminChangesFromItsSettings(t *testing.T) {
	client := superAdmin(t)
	spaceIn(t, client, "vinyl", models.InternalSpace, models.French)
	const settings = "/admin/settings"

	assertLanguage(client.Get(settings).AssertOK(), "fr").
		AssertTitle("Paramètres · Omnia").
		AssertInertia("Settings/Edit").
		AssertPropMissing("id")
	assertLanguage(client.From(settings).Put(settings, url.Values{"language": {"en"}}).AssertRedirect(settings), "en")

	client.AssertDatabaseHas("admin_settings", db.Values{"language": "en"})
	client.AssertDatabaseHas("spaces", db.Values{"tenant_id": "vinyl", "language": "fr"})
}

func TestOnlyThoseWithAccessChangeALanguage(t *testing.T) {
	client := tests.New(t)
	spaceIn(t, client, "vinyl", models.InternalSpace, models.French)
	member := client.Create(factories.User)

	for _, visitor := range []*laraveltest.Client{client, client.ActingAs(&member)} {
		for _, place := range []string{"/admin", "/spaces/vinyl"} {
			visitor.Put(place+"/settings", url.Values{"language": {"en"}}).AssertRedirect(place + "/sign-in")
		}
	}

	client.AssertDatabaseHas("admin_settings", db.Values{"language": "fr"})
	client.AssertDatabaseHas("spaces", db.Values{"tenant_id": "vinyl", "language": "fr"})
}

func TestTheDevtoolsFindTheCodeInEveryLanguage(t *testing.T) {
	for _, language := range models.Languages {
		t.Run(string(language), func(t *testing.T) {
			client := local(t)
			box := fakeMailpit(client)
			admin := client.Create(factories.User.State(factories.SuperAdmin))
			speak(t, client, places.Admin, language)
			askForCode(client, admin.Email)
			code := lastCode(t, box.emails)

			// The language can change between the email and the devtools.
			speak(t, client, places.Admin, models.DefaultLanguage)

			assertMailedCode(client, mailedCodePath, code)
		})
	}
}

func TestTheAdminHasOneRowOfSettings(t *testing.T) {
	client := tests.New(t)

	settings, err := model.Query[models.AdminSettings]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(settings) != 1 || settings[0].ID != models.AdminSettingsID || settings[0].Language != models.French {
		t.Errorf("the settings of the admin are %+v", settings)
	}
}

func TestEveryTextIsTranslated(t *testing.T) {
	data, err := fs.ReadFile(lang.Files, "fr.json")
	if err != nil {
		t.Fatal(err)
	}
	var entries map[string]jsontext.Value
	if err := json.Unmarshal(data, &entries); err != nil {
		t.Fatal(err)
	}

	placeholder := regexp.MustCompile(`:[a-z]+`)
	placeholders := func(text string) []string {
		found := placeholder.FindAllString(text, -1)
		slices.Sort(found)

		return slices.Compact(found)
	}
	for english, value := range entries {
		// A plain text is one form, and a plural one has several.
		forms := map[string]string{}
		var text string
		if err := json.Unmarshal(value, &text); err == nil {
			forms[""] = text
		} else if err := json.Unmarshal(value, &forms); err != nil {
			t.Fatalf("%q: %v", english, err)
		}
		for _, form := range slices.Sorted(maps.Keys(forms)) {
			if forms[form] == "" {
				t.Errorf("%q has no translation", english)
			} else if got, want := placeholders(forms[form]), placeholders(english); !slices.Equal(got, want) {
				t.Errorf("the translation of %q has the placeholders %v, want %v", english, got, want)
			}
		}
	}
}
