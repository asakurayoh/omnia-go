package profiles

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/models"
	"app/places"
)

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: lang.Get(r, "Profile")})

	place, user := places.Current(r), models.CurrentUser(r)

	return inertia.Render("Profiles/Show", inertia.Props{
		"place": place,
		"email": user.Email,
		"role":  place.RoleOf(user),
	})
}
