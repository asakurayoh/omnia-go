// Package items changes the items of a space.
package items

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/collectiontypes"
	"app/places"
)

type itemForm struct {
	// Values is what was typed, by the ID of the field. The type checks it. A text of
	// spaces only arrives as null, which a string would refuse.
	Values map[string]*string `json:"values"`
}

func (f *itemForm) typed() map[string]string {
	typed := make(map[string]string, len(f.Values))
	for id, value := range f.Values {
		typed[id] = ""
		if value != nil {
			typed[id] = *value
		}
	}

	return typed
}

func Store(r *web.Request) *web.Response {
	collection, itemType, err := collectiontypes.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[itemForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.CreateItem(r, collection.ID, itemType.ID, form.typed())
	if invalid, ok := errors.AsType[*actions.InvalidItemError](err); ok {
		return web.InvalidErrors(invalid.Fields)
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "The item was added.")

	return web.Redirect(places.Current(r).CollectionTypePath(collection.ID, itemType.ID))
}
