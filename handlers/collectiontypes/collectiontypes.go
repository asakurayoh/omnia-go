// Package collectiontypes shows the page of a type of item in a collection.
package collectiontypes

import (
	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/places"
)

type shownCollection struct {
	Name string `json:"name"`
}

type shownType struct {
	Plural string `json:"plural"`
	Icon   string `json:"icon"`
}

func Show(r *web.Request) *web.Response {
	collection, err := tenancy.FromRoute[models.Collection](r, "collection")
	if err != nil {
		return web.Fail(err)
	}
	// A type that the collection doesn't accept isn't found either.
	itemType, err := tenancy.Query[models.ItemType](r).
		HasWhere("collections", func(q *model.Builder[models.Collection]) *model.Builder[models.Collection] {
			return q.WhereEq("collections.id", collection.ID)
		}).
		FromRoute(r, "item_type")
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: itemType.Plural})

	return inertia.Render("CollectionTypes/Show", inertia.Props{
		"place":      places.Current(r),
		"collection": shownCollection{Name: collection.Name},
		"type":       shownType{Plural: itemType.Plural, Icon: itemType.Icon},
	})
}
