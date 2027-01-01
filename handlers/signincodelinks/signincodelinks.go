// Package signincodelinks leads from the email of a sign-in code to the page where
// it is typed, in any browser.
package signincodelinks

import (
	"errors"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/signincodes"
	"app/places"
)

// Show remembers the email of the link, as asking for a code does. A refused link
// changes nothing.
func Show(r *web.Request) *web.Response {
	place := places.Current(r)
	email, err := actions.EmailOfSignInCodeLink(r, place, r.URL.Query().Get("link"))
	if errors.Is(err, actions.ErrSignInCodeLinkRefused) {
		return places.RedirectFromLink(place.SignInPath())
	}
	if err != nil {
		return web.Fail(err)
	}

	signincodes.Remember(r, email)

	return places.RedirectFromLink(place.SignInCodePath())
}
