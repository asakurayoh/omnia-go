package feature_test

import (
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome")
}

func TestTheApplicationNameIgnoresTheEnvironment(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_NAME":       "Another name",
		"MAIL_FROM_NAME": "Another sender",
	}))

	client.Get("/").AssertOK().AssertProp("name", "Omnia")

	if sender := config.From(client.Context()).Mail.FromName; sender != "Omnia" {
		t.Errorf("mail sender name = %q, want %q", sender, "Omnia")
	}
}
