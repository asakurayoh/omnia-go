package tests

import (
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/bootstrap"
	"app/models"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	return Boot(t, bootstrap.Options(), with...)
}

// Boot is New for an application with other options, such as one more listener. The
// language of the admin is already confirmed, so that super admins reach every page.
// Its row stays locked until the test ends: boot one application per test, or subtest.
func Boot(t testing.TB, options laravel.Options, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"APP_URL":              "http://example.com", // The host that the test client requests.
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"TENANCY_STORAGE_ROOT": t.TempDir(),
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	client := laraveltest.New(t, options, with...)
	if _, err := model.Query[models.AdminSettings]().Update(client.Context(), db.Values{"language_confirmed": true}); err != nil {
		t.Fatal(err)
	}

	return client
}
