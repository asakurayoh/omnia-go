package places

import (
	"context"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

const (
	intendedPage = "intended"
	openedFrom   = "opened-from"
)

// account is the signed-in account, as the navigation of every page shows it.
type account struct {
	// Name is empty until the person gives it.
	Name  string `json:"name"`
	Email string `json:"email"`
}

// RequireAccess sends people without access to the current place to its sign-in
// page, and shares their account with the pages of those who have it, with the
// menu of the space when the place is one. A space that closed with the admin leads
// back there.
type RequireAccess struct{}

func (RequireAccess) Handle(r *web.Request, next web.Next) *web.Response {
	closed, err := closeWithAdmin(r)
	if err != nil {
		return web.Fail(err)
	}
	if closed {
		return RedirectToAdmin(r)
	}

	if hasAccess(r) {
		// Only here: sign-in pages must answer the same to everyone.
		user := models.CurrentUser(r)
		inertia.Share(r, "account", account{Name: user.Name, Email: user.Email})
		if Current(r).Space != nil {
			// Read when a page renders: after the change that the request makes, and
			// never for a redirect. Only r is sure to run for the tenant of the space.
			inertia.Share(r, "menu", inertia.Lazy(func(context.Context) (menu, error) { return menuOf(r) }))
		}

		return next(r)
	}

	rememberIntended(r)

	return web.Redirect(Current(r).SignInPath())
}

// rememberIntended keeps the requested page for RedirectIntended.
func rememberIntended(r *web.Request) {
	if r.Method == http.MethodGet {
		r.Session().Put(Current(r).SessionKey(intendedPage), r.URL.RequestURI())
	}
}

// RedirectIfAccess sends people who already have access to the current place to its home page.
type RedirectIfAccess struct{}

func (RedirectIfAccess) Handle(r *web.Request, next web.Next) *web.Response {
	if _, err := closeWithAdmin(r); err != nil {
		return web.Fail(err)
	}
	if hasAccess(r) {
		return web.Redirect(Current(r).HomePath())
	}

	return next(r)
}

// RedirectIntended goes to the page that RequireAccess or RequireSetup refused, or
// else to the home page of the current place.
func RedirectIntended(r *web.Request) *web.Response {
	place := Current(r)
	if page, ok := r.Session().Pull[string](place.SessionKey(intendedPage)); ok {
		return web.Redirect(page)
	}

	return web.Redirect(place.HomePath())
}

// RedirectFromLink answers a request whose address, or the next one, must stay
// private: it keeps both out of the caches and of the Referer header.
func RedirectFromLink(address string) *web.Response {
	return web.Redirect(address).
		WithHeader("Cache-Control", "no-store").
		WithHeader("Referrer-Policy", "no-referrer")
}

func hasAccess(r *web.Request) bool {
	user, place := models.CurrentUser(r), Current(r)
	if user == nil || !place.Allows(user) {
		return false
	}

	return place.AllowsCode(user) || OpenedFromAdmin(r)
}
