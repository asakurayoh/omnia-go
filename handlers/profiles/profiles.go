// Package profiles shows and changes the signed-in account, in any place.
package profiles

import (
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/places"
)

type profile struct {
	Name string `json:"name"`
}

func (f *profile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, models.NameRules()...),
	)
}

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: lang.Get(r, "Profile")})

	place, user := places.Current(r), models.CurrentUser(r)

	return inertia.Render("Profiles/Show", inertia.Props{
		"place": place,
		"name":  user.Name,
		"email": user.Email,
		"role":  place.RoleOf(user),
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[profile]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, models.CurrentUser(r), db.Values{"name": form.Name}); err != nil {
		return web.Fail(err)
	}
	// The back button must not show the previous name, which every page has.
	inertia.ClearHistory(r)
	inertia.Flash(r, "toast", "Your name was saved.")

	return web.Redirect(places.Current(r).Path + "/profile")
}
