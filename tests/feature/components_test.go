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
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production"}))

	client.Get("/_components").AssertStatus(http.StatusNotFound)
}
