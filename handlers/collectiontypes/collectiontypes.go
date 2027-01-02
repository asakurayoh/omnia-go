// Package collectiontypes shows the items of a type in a collection.
package collectiontypes

import (
	"context"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/models"
	"app/places"
)

const itemsPerPage = 50

type shownCollection struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type shownType struct {
	ID         int64                 `json:"id"`
	Name       string                `json:"name"`
	Plural     string                `json:"plural"`
	Icon       string                `json:"icon"`
	Definition models.ItemDefinition `json:"definition"`
}

type listedItem struct {
	ID int64 `json:"id"`
	models.ItemName
}

// FromRoute returns the collection and the type of the address. A type that the
// collection doesn't accept isn't found.
func FromRoute(r *web.Request) (models.Collection, models.ItemType, error) {
	collection, err := tenancy.FromRoute[models.Collection](r, "collection")
	if err != nil {
		return models.Collection{}, models.ItemType{}, err
	}
	itemType, err := tenancy.Query[models.ItemType](r).
		HasWhere("collections", func(q *model.Builder[models.Collection]) *model.Builder[models.Collection] {
			return q.WhereEq("collections.id", collection.ID)
		}).
		FromRoute(r, "item_type")

	return collection, itemType, err
}

func Show(r *web.Request) *web.Response {
	collection, itemType, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: itemType.Plural})

	return inertia.Render("CollectionTypes/Show", inertia.Props{
		"place":      places.Current(r),
		"collection": shownCollection{ID: collection.ID, Name: collection.Name},
		"type": shownType{
			ID:         itemType.ID,
			Name:       itemType.Name,
			Plural:     itemType.Plural,
			Icon:       itemType.Icon,
			Definition: itemType.Definition.V,
		},
		// Only r is sure to run for the tenant of the space.
		"items": inertia.Scroll(func(context.Context) (any, error) { return itemsOf(r, collection, itemType) }),
	})
}

// itemsOf returns a page of the items of the type in the collection, the last one
// added first.
func itemsOf(
	r *web.Request,
	collection models.Collection,
	itemType models.ItemType,
) (*pagination.CursorPaginator[listedItem], error) {
	items, err := tenancy.Query[models.Item](r).
		WhereEq("collection_id", collection.ID).
		WhereEq("item_type_id", itemType.ID).
		OrderByDesc("id").
		CursorPaginate(r, r.Page(itemsPerPage))
	if err != nil {
		return nil, err
	}

	return items.Map(func(item models.Item) listedItem {
		return listedItem{ID: item.ID, ItemName: itemType.NameOf(r, item.Values.V)}
	}), nil
}
