package feature_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/crypt"

	"app/bootstrap"
)

func TestTheApplicationRefusesToStartWithAnIncompleteAddress(t *testing.T) {
	for _, name := range []string{"APP_URL", "REMOTE_URL"} {
		env := map[string]string{
			"APP_ENV":      "local",
			"APP_KEY":      crypt.GenerateKey(crypt.AES256CBC),
			"APP_URL":      "https://example.com",
			"DATABASE_URL": "postgres://db:db@db/db",
		}
		env[name] = "example.com"

		options := bootstrap.Options()
		options.Env = config.NewEnv(env)
		app, err := laravel.New(options)
		if err == nil {
			_ = app.Close()
			t.Errorf("the application started with %s=example.com", name)
		} else if !strings.Contains(err.Error(), name+" is set to") {
			t.Errorf("starting with %s=example.com returned %v, which doesn't name it", name, err)
		}
	}
}
