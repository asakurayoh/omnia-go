package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestTheDevtoolsShowLocally(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))
	links := map[string]string{"admin": "/admin", "mailpit": "https://example.com:8026", "components": "/_components", "language": "/admin/devtools/language"}

	client.Get("/").AssertOK().AssertProp("devtools", links)
	client.Get("/missing").AssertInertia("Error").AssertProp("devtools", links)
}

func TestTheLinksOfTheDevtoolsFollowTheHost(t *testing.T) {
	remote := "https://my-computer.example.ts.net"
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local", "REMOTE_URL": remote}))
	subdomainSpace(t, client, "acme", "marie@example.com")

	client.Get(subdomainAddress+"/sign-in").AssertProp("devtools", map[string]string{
		"admin": "http://example.com/admin", "mailpit": "https://example.com:8026", "components": "", "language": "/devtools/language",
	})
	client.Get(remote+"/").AssertProp("devtools", map[string]string{
		"admin": "/admin", "mailpit": "", "components": "/_components", "language": "/admin/devtools/language",
	})
}

func TestTheDevtoolsDoNotShowInProduction(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production"}))

	client.Get("/").AssertOK().AssertProp("devtools", nil)
}

func TestTheDevtoolsChangeTheLanguageOfThePageWithoutSigningIn(t *testing.T) {
	const ofAdmin, ofVinyl, ofAcme = "/admin/devtools/language", "/spaces/vinyl/devtools/language", "/devtools/language"
	pages := []struct{ host, path, address, speaks string }{
		{"", "/", ofAdmin, "admin"},
		{"", "/nothing", ofAdmin, "admin"},
		{"", "/_components", ofAdmin, "admin"},
		{"", "/admin/sign-in", ofAdmin, "admin"},
		{"", "/spaces/vinyl/sign-in", ofVinyl, "vinyl"},
		{"", "/spaces/vinyl/nothing", ofVinyl, "vinyl"},
		{subdomainAddress, "/sign-in", ofAcme, "acme"},
		{subdomainAddress, "/nothing", ofAcme, "acme"},
	}
	for _, page := range pages {
		t.Run(page.host+page.path, func(t *testing.T) {
			client := local(t)
			ownedSpace(t, client, "vinyl", "marie@example.com")
			subdomainSpace(t, client, "acme", "marie@example.com")
			assertLanguage(client.Get(page.host+page.path), "fr").AssertProp("devtools.language", page.address)

			response := client.From(page.host+page.path).Put(page.host+page.address, url.Values{"language": {"en"}})

			assertLanguage(response.AssertRedirect(page.host+page.path), "en")
			language := func(place string) string {
				if place == page.speaks {
					return "en"
				}

				return "fr"
			}
			client.AssertDatabaseHas("admin_settings", db.Values{"language": language("admin")})
			for _, space := range []string{"vinyl", "acme"} {
				client.AssertDatabaseHas("spaces", db.Values{"tenant_id": space, "language": language(space)})
			}
		})
	}
}

func TestTheDevtoolsRefuseAnUnknownLanguage(t *testing.T) {
	client := local(t)

	client.From("/").Put("/admin/devtools/language", url.Values{"language": {"es"}}).AssertInvalid("language")

	client.AssertDatabaseHas("admin_settings", db.Values{"language": "fr"})
}

func TestTheDevtoolsDoNotConfirmTheLanguageOfAPlace(t *testing.T) {
	client := local(t)
	untouchedSpace(t, client, newSpace("vinyl", "marie@example.com"))

	client.Put("/spaces/vinyl/devtools/language", url.Values{"language": {"en"}})

	client.AssertDatabaseHas("spaces", db.Values{"tenant_id": "vinyl", "language": "en", "language_confirmed": false})
}

func TestTheLanguageOfTheDevtoolsHasNoRouteOutsideLocal(t *testing.T) {
	for _, environment := range []string{"testing", "production"} {
		t.Run(environment, func(t *testing.T) {
			client := inEnvironment(t, environment)
			ownedSpace(t, client, "vinyl", "marie@example.com")
			subdomainSpace(t, client, "acme", "marie@example.com")

			for _, place := range []string{"/admin", "/spaces/vinyl", subdomainAddress} {
				client.Put(place+"/devtools/language", url.Values{"language": {"en"}}).AssertNotFound()
			}
		})
	}
}
