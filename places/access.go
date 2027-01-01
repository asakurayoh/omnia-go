package places

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

const intendedPage = "intended"

// account is the signed-in account, as the navigation of every page shows it.
type account struct {
	Email string `json:"email"`
}

// RequireAccess sends people without access to the current place to its sign-in
// page, and shares their account with the pages of those who have it.
type RequireAccess struct{}

func (RequireAccess) Handle(r *web.Request, next web.Next) *web.Response {
	if hasAccess(r) {
		// Only here: sign-in pages must answer the same to everyone.
		inertia.Share(r, "account", account{Email: models.CurrentUser(r).Email})

		return next(r)
	}

	place := Current(r)
	if r.Method == http.MethodGet {
		r.Session().Put(place.SessionKey(intendedPage), r.URL.RequestURI())
	}

	return web.Redirect(place.SignInPath())
}

// RedirectIfAccess sends people who already have access to the current place to its home page.
type RedirectIfAccess struct{}

func (RedirectIfAccess) Handle(r *web.Request, next web.Next) *web.Response {
	if hasAccess(r) {
		return web.Redirect(Current(r).HomePath())
	}

	return next(r)
}

// RedirectIntended goes to the page that RequireAccess refused, or else to the home page of the current place.
func RedirectIntended(r *web.Request) *web.Response {
	place := Current(r)
	if page, ok := r.Session().Pull[string](place.SessionKey(intendedPage)); ok {
		return web.Redirect(page)
	}

	return web.Redirect(place.HomePath())
}

func hasAccess(r *web.Request) bool {
	user := models.CurrentUser(r)

	return user != nil && Current(r).Allows(user)
}
