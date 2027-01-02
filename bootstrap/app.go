package bootstrap

import (
	"errors"

	smtp "github.com/larapack/laravel-go-smtp"
	tenancy "github.com/orhan17/laravel-tenancy-go"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	translation "go.laravel.com/lang"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/handlers/signinlinks"
	"app/jobs"
	"app/lang"
	"app/listeners"
	"app/mails"
	"app/models"
	"app/places"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: configure,
		Register:  register,
		Packages:  []laravel.Package{tenancy.New(configureTenancy)},

		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Locally, the DDEV router terminates TLS.
			if cfg.App.Env == config.Local {
				m.TrustedProxies = []string{"*"}
			}

			// KnownHost runs first, so that an unknown host gets nothing but its 404,
			// inside SecurityHeaders, which apply to that answer too.
			m.Global.Remove(middleware.SecurityHeaders{}, middleware.TrustHosts{})
			m.Global.Prepend(middleware.SecurityHeaders{}, places.KnownHost{})
			m.API.Prepend(places.MainDomain{})

			// The texts around the fields of a header keep their spaces, as in ", volume ".
			m.Replace(middleware.TrimStrings{Except: []string{
				"definition.headings.*.before",
				"definition.headings.*.after",
			}})

			// First, so that even a refused CSRF token is answered in the language of the place.
			m.Web.Remove(middleware.EncryptCookies{})
			m.Web.Prepend(places.Localize{}, middleware.EncryptCookies{}, places.SeparateAdminSession{})
			m.Web.Append(places.SeparateSessions{}, auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
				// With ClearHistory at sign-in and sign-out, the back button can't show the pages again.
				EncryptHistory: true,
			})
		},
		Errors: web.Errors{
			Render: renderError,
			// A refused sign-in code can still be valid: keep it out of the session.
			DontFlash: []string{"code"},
		},
		Views:        resources.Views,
		Translations: lang.Files,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func configure(cfg *config.Config, _ *config.Env) {
	cfg.App.Name = "Omnia"
	// Laravel copies the name here before it calls configure.
	cfg.Mail.FromName = cfg.App.Name
	// Requests outside places.Localize answer in it.
	cfg.App.Locale = string(models.DefaultLanguage)
	// The texts of the code are in English, which therefore has no file.
	cfg.App.FallbackLocale = string(models.English)
	// Without a domain, a browser sends its cookies back to the exact host that set them.
	cfg.Session.Domain = ""
}

// configureTenancy keeps every tenant in the application's database. It is set in
// code: by default, the package creates a database for each tenant.
func configureTenancy(cfg *tenancy.Config) {
	cfg.Database = tenancy.Shared
}

// register adds the mailer for Mailpit, which DDEV runs beside the application.
func register(app *laravel.Registrar) error {
	if app.Config().App.Env != config.Local {
		return nil
	}

	mailpit, err := smtp.New(smtp.Config{Host: "127.0.0.1", Port: 1025, Security: smtp.Plaintext})
	if err != nil {
		return err
	}
	app.Mailer(mails.Mailpit, mailpit)

	return nil
}

// renderError sends people back to the list of spaces when the CSRF token of the
// form that opens a space is no longer the one of their session: the answer fills a
// new tab.
func renderError(r *web.Request, err error) *web.Response {
	if errors.Is(err, middleware.ErrCSRFTokenMismatch) && r.Route().Name == signinlinks.StoreRoute {
		return web.Redirect(places.AdminSpacesPath)
	}

	return nil
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":     config.From(r).App.Name,
		"locale":   translation.Locale(r),
		"devtools": devtools(r),
		"status":   r.Session().Get("status"),
	}, nil
}

// devtoolsAddresses are the links of the devtools, where an empty one is hidden, and
// the address that saves the language of the page.
type devtoolsAddresses struct {
	Admin      string `json:"admin"`
	Mailpit    string `json:"mailpit"`
	Components string `json:"components"`
	Language   string `json:"language"`
}

// devtools returns nil outside local, where the devtools don't exist.
func devtools(r *web.Request) *devtoolsAddresses {
	app, hosts := config.From(r).App, services.From(r).Hosts
	if app.Env != config.Local {
		return nil
	}

	addresses := &devtoolsAddresses{
		Admin:      places.Admin.Path,
		Components: "/_components",
		Language:   places.Localized(r).Path + "/devtools/language",
	}
	if places.SpaceOfHost(r) != nil {
		addresses.Admin, addresses.Components = places.Admin.Address(r), ""
	}
	// Another device can't reach Mailpit, which DDEV serves on its default port.
	if services.NormalizeHost(r.Hostname()) != hosts.Remote {
		addresses.Mailpit = "https://" + hosts.Main + ":8026"
	}

	return addresses
}
