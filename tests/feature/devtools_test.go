package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestTheDevtoolsShowLocally(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))
	links := map[string]string{"admin": "/admin", "mailpit": "https://example.com:8026", "components": "/_components"}

	client.Get("/").AssertOK().AssertProp("devtools", links)
	client.Get("/missing").AssertInertia("Error").AssertProp("devtools", links)
}

func TestTheLinksOfTheDevtoolsFollowTheHost(t *testing.T) {
	remote := "https://my-computer.example.ts.net"
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local", "REMOTE_URL": remote}))
	subdomainSpace(t, client, "acme", "marie@example.com")

	client.Get(subdomainAddress+"/sign-in").AssertProp("devtools", map[string]string{
		"admin": "http://example.com/admin", "mailpit": "https://example.com:8026", "components": "",
	})
	client.Get(remote+"/").AssertProp("devtools", map[string]string{
		"admin": "/admin", "mailpit": "", "components": "/_components",
	})
}

func TestTheDevtoolsDoNotShowInProduction(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production"}))

	client.Get("/").AssertOK().AssertProp("devtools", nil)
}
