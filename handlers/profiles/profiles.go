package profiles

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/places"
)

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Profile"})

	return inertia.Render("Profiles/Show", inertia.Props{
		"place": places.Current(r),
		"email": models.CurrentUser(r).Email,
		"role":  "Super admin",
	})
}
