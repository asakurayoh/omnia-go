// Package collections shows and changes the collections of a space.
package collections

import (
	"context"
	"errors"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/places"
)

type collectionForm struct {
	Name    string  `json:"name"`
	TypeIDs []int64 `json:"types"`
}

func (f *collectionForm) Rules(r *web.Request) (validation.Rules, error) {
	// Without any type in the space, a collection can still be renamed.
	needsType := r.PathValue("collection") == ""
	if !needsType {
		var err error
		if needsType, err = models.HasItemTypes(r); err != nil {
			return validation.Rules{}, err
		}
	}

	return validation.For(f,
		rule.Field(&f.Name, models.LabelRules()...),
		rule.Field(&f.TypeIDs, rule.When(needsType, rule.Required.Message("Choose at least one type."))),
	), nil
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

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[collectionForm]()
	if err != nil {
		return web.Fail(err)
	}

	return done(r, actions.CreateCollection(r, form.Name, form.TypeIDs), "The collection was created.")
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

	return done(r, actions.UpdateCollection(r, &collection, form.Name, form.TypeIDs), "The collection was saved.")
}

func Destroy(r *web.Request) *web.Response {
	collection, err := tenancy.FromRoute[models.Collection](r, "collection")
	if err != nil {
		return web.Fail(err)
	}

	return done(r, model.Delete(r, &collection), "The collection was deleted.")
}

// done answers a change: back to the list with the message, or with what went wrong.
func done(r *web.Request, err error, message string) *web.Response {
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

	return web.Redirect(places.Current(r).CollectionsPath())
}
