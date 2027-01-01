// Package signinlinks opens the spaces to the super admins, who are already signed
// in to the admin.
package signinlinks

import (
	"errors"
	"net/url"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/sessions"
	"app/models"
	"app/places"
)

// StoreRoute is the name of the route of Store.
const StoreRoute = "sign-in-links.store"

// Store opens a space from the admin.
func Store(r *web.Request) *web.Response {
	space, err := model.FromRoute[models.Space](r)
	if err != nil {
		return web.Fail(err)
	}
	link, err := actions.CreateSignInLink(r, &space, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	// An internal space opens on the current host, which isn't always the one of its address.
	if space.Access == models.InternalSpace {
		address, err := url.Parse(link)
		if err != nil {
			return web.Fail(err)
		}
		link = address.RequestURI()
	}

	return redirect(link)
}

// Show signs in with the link, in the space. A refused link changes
// nothing: the sign-in page leads those who already have access to the home page.
func Show(r *web.Request) *web.Response {
	place := places.Current(r)
	user, err := actions.RedeemSignInLink(r, place.Space, r.URL)
	if errors.Is(err, actions.ErrSignInLinkRefused) {
		return redirect(place.SignInPath())
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := sessions.Start(r, user); err != nil {
		return web.Fail(err)
	}
	places.Open(r, user)

	return redirect(place.HomePath())
}

// redirect keeps the link out of the caches and of the Referer header.
func redirect(address string) *web.Response {
	return web.Redirect(address).
		WithHeader("Cache-Control", "no-store").
		WithHeader("Referrer-Policy", "no-referrer")
}
