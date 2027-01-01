package places

import (
	"cmp"
	"context"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Localize puts the request in the language of its place: the space of its host
// or of its address, and otherwise the admin. Put it before every middleware
// that can answer, inertia.Middleware among them, which renders the error pages
// with its own request.
type Localize struct{}

func (Localize) Handle(r *web.Request, next web.Next) *web.Response {
	place, language, err := localizedPlace(r)
	if err != nil {
		return web.Fail(err)
	}

	ctx := context.WithValue(lang.WithLocale(r, string(language)), localizedKey{}, place)
	// The head package takes the title of an error page from the status, in
	// English, and only its configuration can replace it. This one replaces the Head
	// option of the application, which has none: add here what it would hold.
	ctx = head.NewContext(ctx,
		head.Config{Errors: errorHead(ctx)},
		head.Page{Name: config.From(r).App.Name, Root: r.Root(), URL: r.URL},
	)

	return next(r.WithContext(ctx))
}

type localizedKey struct{}

// Localized returns the place whose language the request is in. Unlike Current, it
// also answers on the pages outside of any place, such as the error pages.
func Localized(ctx context.Context) Place {
	return ctx.Value(localizedKey{}).(Place)
}

var validShortName = regexp.MustCompile("^" + models.ShortNamePattern + "$")

// localizedPlace returns the place that gives its language to the request, and this language.
func localizedPlace(r *web.Request) (Place, models.Language, error) {
	if space := SpaceOfHost(r); space != nil {
		return OfSpace(space), space.Language, nil
	}

	// Read from the path rather than from the route, which a page that doesn't
	// exist has none of: its 404 is in the language of the space too.
	if rest, ok := strings.CutPrefix(r.URL.Path, models.InternalSpacesPath); ok {
		// Anyone writes an address: what can't be a short name isn't looked up.
		if shortName, _, _ := strings.Cut(rest, "/"); validShortName.MatchString(shortName) {
			space, err := internalSpace(r, shortName)
			if err == nil {
				return OfSpace(&space), space.Language, nil
			}
			if !db.IsNotFound(err) {
				return Place{}, "", err
			}
		}
	}

	settings, err := model.Find[models.AdminSettings](r, models.AdminSettingsID)

	return Admin, settings.Language, err
}

// errorHead gives error pages the phrase of their status as a title, in the language of ctx.
func errorHead(ctx context.Context) func(status int) head.Head {
	return func(status int) head.Head {
		return head.Head{Title: lang.Get(ctx, statusPhrase(status))}
	}
}

// statusPhrase returns the English phrase that the framework shows for the status.
func statusPhrase(status int) string {
	switch status {
	case http.StatusRequestEntityTooLarge:
		return "Content Too Large"
	case http.StatusUnprocessableEntity:
		return "Unprocessable Content"
	case http.StatusInternalServerError:
		return "Server Error"
	}

	return cmp.Or(http.StatusText(status), "Error")
}
