// Package homes shows the home page of any place.
package homes

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/collections"
	"app/models"
	"app/places"
)

func Show(r *web.Request) *web.Response {
	place, user := places.Current(r), models.CurrentUser(r)
	// Without a title, the tab shows the name of the application alone.
	head.Merge(r, head.Head{Title: place.Name})

	setup, err := places.SetupOf(r, place, user)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{}
	if place.Space != nil {
		// For the welcome, the dialog of a first collection, and the numbers of items.
		props, err = collections.Listed(r)
		if err != nil {
			return web.Fail(err)
		}
	} else {
		props["address"] = place.Address(r)
		props["email"] = user.Email
		props["role"] = place.RoleOf(user)
	}
	props["place"] = place
	if setup.Pending() {
		props["setup"] = setup
	}

	return inertia.Render("Homes/Show", props)
}
