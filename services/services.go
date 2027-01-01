package services

import (
	"context"
	"errors"
	"net/url"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// MainHosts are the hosts of the main domain, without their port.
	MainHosts []string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{MainHosts: mainHosts(env, app.Config().App.Env)}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// mainHosts returns the host of APP_URL and, locally, the one that another
// device uses (see docs/remote-access.md).
func mainHosts(env *config.Env, environment config.Environment) []string {
	hosts := []string{env.Value("APP_URL", "localhost", hostOf)}

	if environment == config.Local {
		if remote := env.Value("REMOTE_URL", "", hostOf); remote != "" {
			hosts = append(hosts, remote)
		}
	}

	return hosts
}

func hostOf(address string) (string, error) {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Hostname() == "" {
		return "", errors.New("isn't a full address, such as https://example.com")
	}

	return parsed.Hostname(), nil
}
