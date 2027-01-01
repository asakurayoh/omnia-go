// Package mailpitcodes lets the devtools show the sign-in code that Mailpit
// received. Its route exists locally only.
package mailpitcodes

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/signincodes"
	"app/places"
)

// Show answers with the code of the email asked for in this session and place,
// or with an empty one.
func Show(r *web.Request) *web.Response {
	code, err := actions.SignInCodeFromMailpit(r, places.Current(r), signincodes.SentTo(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"code": code}).WithHeader("Cache-Control", "no-store")
}
