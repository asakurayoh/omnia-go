package spaces

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/places"
)

func Index(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Spaces"})

	return inertia.Render("Spaces/Index", inertia.Props{"place": places.Current(r)})
}
