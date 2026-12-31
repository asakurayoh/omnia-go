package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestTheComponentsPageRendersLocally(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))

	client.Get("/_components").AssertOK().AssertInertia("Components")
}

func TestTheComponentsPageDoesNotExistInProduction(t *testing.T) {
	// Production answers only the host in APP_URL, and the test client requests example.com.
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV": "production",
		"APP_URL": "http://example.com",
	}))

	client.Get("/_components").AssertStatus(http.StatusNotFound)
}
