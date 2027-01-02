// Package collections shows and changes the collections of a space.
package collections

import (
	"context"
	"errors"
	"time"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/collectiontypes"
	"app/models"
	"app/places"
)

type collectionForm struct {
	Name    string  `json:"name"`
	TypeIDs []int64 `json:"types"`
}

func (f *collectionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, models.LabelRules()...),
	)
}

type listedCollection struct {
	ID      int64   `json:"id"`
	Name    string  `json:"name"`
	TypeIDs []int64 `json:"typeIds"`
	// ItemCounts are by the ID of the type.
	ItemCounts map[int64]int `json:"itemCounts"`
}

func Index(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: lang.Get(r, "Collections")})

	props, err := Listed(r)
	if err != nil {
		return web.Fail(err)
	}
	props["place"] = places.Current(r)

	return inertia.Render("Collections/Index", props)
}

// Listed returns the props "types" and "collections" of the current space, both
// in order, as the dialog of a collection needs them.
func Listed(ctx context.Context) (inertia.Props, error) {
	types, err := tenancy.Query[models.ItemType](ctx).Scope(models.InOrder).Get(ctx)
	if err != nil {
		return nil, err
	}
	collections, err := tenancy.Query[models.Collection](ctx).With("item_types").Scope(models.InOrder).Get(ctx)
	if err != nil {
		return nil, err
	}

	counts, err := models.CountItems(ctx)
	if err != nil {
		return nil, err
	}

	listed := make([]listedCollection, len(collections))
	for i, collection := range collections {
		ids := make([]int64, len(collection.ItemTypes))
		for j, itemType := range collection.ItemTypes {
			ids[j] = itemType.ID
		}
		listed[i] = listedCollection{
			ID:         collection.ID,
			Name:       collection.Name,
			TypeIDs:    ids,
			ItemCounts: counts.ByType(collection.ID),
		}
	}

	return inertia.Props{"types": models.TypeLinks(types), "collections": listed}, nil
}

const newestPerType = 5

// shownType is a type of the collection, with its last items added.
type shownType struct {
	collectiontypes.ShownType
	// Count is the number of items of the type in the collection.
	Count  int          `json:"count"`
	Newest []newestItem `json:"newest"`
}

type newestItem struct {
	collectiontypes.ListedItem
	AddedAt time.Time `json:"addedAt"`
}

func Show(r *web.Request) *web.Response {
	collection, err := tenancy.FromRoute[models.Collection](r, "collection")
	if err != nil {
		return web.Fail(err)
	}
	types, err := typesOf(r, collection)
	if err != nil {
		return web.Fail(err)
	}
	spaceHasTypes, err := models.HasItemTypes(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: collection.Name})

	return inertia.Render("Collections/Show", inertia.Props{
		"place":         places.Current(r),
		"collection":    collectiontypes.ShownCollection{ID: collection.ID, Name: collection.Name},
		"types":         types,
		"spaceHasTypes": spaceHasTypes,
	})
}

// typesOf returns the types that the collection accepts, in order.
func typesOf(r *web.Request, collection models.Collection) ([]shownType, error) {
	types, err := tenancy.Query[models.ItemType](r).
		Scope(models.AcceptedBy(collection.ID)).
		Scope(models.InOrder).
		Get(r)
	if err != nil {
		return nil, err
	}
	counts, err := models.CountItems(r)
	if err != nil {
		return nil, err
	}
	items, err := tenancy.Query[models.Item](r).
		WhereEq("collection_id", collection.ID).
		OrderByDesc("id").
		Limit(newestPerType).
		LimitPer("item_type_id").
		Get(r)
	if err != nil {
		return nil, err
	}

	byType := counts.ByType(collection.ID)
	shown := make([]shownType, len(types))
	for i, itemType := range types {
		newest := []newestItem{}
		for _, item := range items {
			if item.ItemTypeID == itemType.ID {
				newest = append(newest, newestItem{collectiontypes.Listed(r, item, itemType), item.CreatedAt})
			}
		}
		_, details := collectiontypes.Shown(collection, itemType)
		shown[i] = shownType{ShownType: details, Count: byType[itemType.ID], Newest: newest}
	}

	return shown, nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[collectionForm]()
	if err != nil {
		return web.Fail(err)
	}

	collection, err := actions.CreateCollection(r, form.Name, form.TypeIDs)
	// Without a type, its page has nothing to offer.
	address := places.Current(r).CollectionsPath()
	if len(form.TypeIDs) > 0 {
		address = places.Current(r).CollectionPath(collection.ID)
	}

	return done(r, err, "The collection was created.", address)
}

func Update(r *web.Request) *web.Response {
	collection, err := tenancy.FromRoute[models.Collection](r, "collection")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[collectionForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.UpdateCollection(r, &collection, form.Name, form.TypeIDs)

	return done(r, err, "The collection was saved.", places.Current(r).CollectionsPath())
}

func Destroy(r *web.Request) *web.Response {
	collection, err := tenancy.FromRoute[models.Collection](r, "collection")
	if err != nil {
		return web.Fail(err)
	}

	err = actions.DeleteCollection(r, &collection)

	return done(r, err, "The collection was deleted.", places.Current(r).CollectionsPath())
}

// done answers a change: to the address with the message, or with what went wrong.
func done(r *web.Request, err error, message, address string) *web.Response {
	if errors.Is(err, actions.ErrNotInSpace) {
		return web.Invalid("types", lang.Get(r, "One of these types no longer exists. Reload the page."))
	}
	if errors.Is(err, actions.ErrTypeInUse) {
		return web.Invalid("types", lang.Get(r, "A type that still has items in the collection can't be removed."))
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", message)

	return web.Redirect(address)
}
