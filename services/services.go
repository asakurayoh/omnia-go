package services

import (
	"context"
	"errors"
	"net/url"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Hosts Hosts
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{Hosts: hosts(env, app.Config().App.Env)}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func hosts(env *config.Env, environment config.Environment) Hosts {
	found := Hosts{Main: env.Value("APP_URL", "localhost", hostOf)}
	if environment == config.Local {
		found.Remote = env.Value("REMOTE_URL", "", hostOf)
	}

	return found
}

func hostOf(address string) (string, error) {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Hostname() == "" {
		return "", errors.New("isn't a full address, such as https://example.com")
	}

	return NormalizeHost(parsed.Hostname()), nil
}
