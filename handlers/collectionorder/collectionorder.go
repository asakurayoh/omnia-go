// Package collectionorder changes the order of the collections of a space.
package collectionorder

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/places"
)

type collectionOrder struct {
	// IDs are those of the collections, in their new order.
	IDs []int64 `json:"ids"`
}

func (f *collectionOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IDs, rule.Required),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[collectionOrder]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SetOrder[models.Collection](r, form.IDs); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(places.Current(r).CollectionsPath())
}
