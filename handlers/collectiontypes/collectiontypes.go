// Package collectiontypes shows the items of a type in a collection.
package collectiontypes

import (
	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/models"
	"app/places"
)

const itemsPerPage = 50

// ShownCollection is what the pages of a type and of its items show of the collection.
type ShownCollection struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// ShownType is what the pages of a type and of its items show of the type.
type ShownType struct {
	ID         int64                 `json:"id"`
	Name       string                `json:"name"`
	Plural     string                `json:"plural"`
	Icon       string                `json:"icon"`
	Definition models.ItemDefinition `json:"definition"`
}

// Shown returns the props "collection" and "type" of a page.
func Shown(collection models.Collection, itemType models.ItemType) (ShownCollection, ShownType) {
	return ShownCollection{ID: collection.ID, Name: collection.Name}, ShownType{
		ID:         itemType.ID,
		Name:       itemType.Name,
		Plural:     itemType.Plural,
		Icon:       itemType.Icon,
		Definition: itemType.Definition.V,
	}
}

// ListedItem is what a list of items shows of each.
type ListedItem struct {
	ID int64 `json:"id"`
	// Thumbnail is an address, or empty.
	Thumbnail string `json:"thumbnail"`
	models.ItemName
}

// Listed returns the item as a list shows it.
func Listed(r *web.Request, item models.Item, itemType models.ItemType) ListedItem {
	return ListedItem{
		ID:        item.ID,
		Thumbnail: places.Current(r).ItemImagePath(item, item.Thumbnail),
		ItemName:  itemType.NameOf(r, item.Values.V),
	}
}

// FromRoute returns the collection and the type of the address. A type that the
// collection doesn't accept isn't found.
func FromRoute(r *web.Request) (models.Collection, models.ItemType, error) {
	collection, err := tenancy.FromRoute[models.Collection](r, "collection")
	if err != nil {
		return models.Collection{}, models.ItemType{}, err
	}
	itemType, err := tenancy.Query[models.ItemType](r).
		Scope(models.AcceptedBy(collection.ID)).
		FromRoute(r, "item_type")

	return collection, itemType, err
}

func Show(r *web.Request) *web.Response {
	collection, itemType, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	items, err := itemsOf(r, collection, itemType)
	if err != nil {
		return web.Fail(err)
	}
	// The last item of the last page was deleted, or the address is an old one.
	if items.CurrentPage() > items.LastPage() {
		return web.Redirect(items.URL(items.LastPage()))
	}

	head.Merge(r, head.Head{Title: itemType.Plural})
	shownCollection, shownType := Shown(collection, itemType)

	return inertia.Render("CollectionTypes/Show", inertia.Props{
		"place":      places.Current(r),
		"collection": shownCollection,
		"type":       shownType,
		"items":      items,
	})
}

// itemsOf returns a page of the items of the type in the collection, the last one
// added first.
func itemsOf(
	r *web.Request,
	collection models.Collection,
	itemType models.ItemType,
) (*pagination.Paginator[ListedItem], error) {
	items, err := tenancy.Query[models.Item](r).
		WhereEq("collection_id", collection.ID).
		WhereEq("item_type_id", itemType.ID).
		OrderByDesc("id").
		Paginate(r, r.Page(itemsPerPage))
	if err != nil {
		return nil, err
	}

	return items.OnEachSide(1).Map(func(item models.Item) ListedItem { return Listed(r, item, itemType) }), nil
}
