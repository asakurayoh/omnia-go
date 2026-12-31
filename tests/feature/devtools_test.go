package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestTheDevtoolsShowLocally(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))

	client.Get("/").AssertOK().AssertProp("devtools", true)
	client.Get("/missing").AssertInertia("Error").AssertProp("devtools", true)
}

func TestTheDevtoolsDoNotShowInProduction(t *testing.T) {
	// Production answers only the host in APP_URL, and the test client requests example.com.
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV": "production",
		"APP_URL": "http://example.com",
	}))

	client.Get("/").AssertOK().AssertProp("devtools", false)
}
