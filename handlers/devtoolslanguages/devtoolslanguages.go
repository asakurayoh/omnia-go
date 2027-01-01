// Package devtoolslanguages lets the devtools change the language of any place,
// without signing in. Its route exists locally only.
package devtoolslanguages

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/settings"
	"app/places"
)

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[settings.Form]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.SetLanguage(r, places.Current(r), form.Language); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
