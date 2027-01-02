// Package itemtypes shows and changes the types of item of a space.
package itemtypes

import (
	"errors"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/places"
)

type itemTypeForm struct {
	Name          string                `json:"name"`
	Plural        string                `json:"plural"`
	Icon          string                `json:"icon"`
	Definition    models.ItemDefinition `json:"definition"`
	CollectionIDs []int64               `json:"collections"`
	// CreateCollection asks for the first collection of the space, named CollectionName.
	CreateCollection bool   `json:"create_collection"`
	CollectionName   string `json:"collection_name"`
	// ConfirmedEffects is what the page showed of the error "effects".
	ConfirmedEffects string `json:"confirmed_effects"`
}

func (f *itemTypeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, models.LabelRules()...),
		rule.Field(&f.Plural,
			rule.Required.Message("Enter a plural."),
			rule.Max(255).Message("Use 255 characters or fewer."),
		),
		rule.Field(&f.Icon,
			rule.Required.Message("Choose an icon."),
			rule.In(models.TypeIcons...).Message("Choose an icon."),
		),
		rule.Field(&f.CollectionName, rule.When(f.CreateCollection, models.LabelRules()...)),
	)
}

func (f *itemTypeForm) details() actions.ItemTypeDetails {
	details := actions.ItemTypeDetails{
		Name:          f.Name,
		Plural:        f.Plural,
		Icon:          f.Icon,
		Definition:    f.Definition,
		CollectionIDs: f.CollectionIDs,

		ConfirmedEffects: f.ConfirmedEffects,
	}
	if f.CreateCollection {
		details.FirstCollection = f.CollectionName
	}

	return details
}

type listedType struct {
	ID            int64                 `json:"id"`
	Name          string                `json:"name"`
	Plural        string                `json:"plural"`
	Icon          string                `json:"icon"`
	Definition    models.ItemDefinition `json:"definition"`
	CollectionIDs []int64               `json:"collectionIds"`
	// ItemCounts are by the ID of the collection.
	ItemCounts map[int64]int `json:"itemCounts"`
}

type listedCollection struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func Index(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: lang.Get(r, "Item types")})

	types, err := tenancy.Query[models.ItemType](r).With("collections").Scope(models.InOrder).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	collections, err := tenancy.Query[models.Collection](r).Scope(models.InOrder).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	counts, err := models.CountItems(r)
	if err != nil {
		return web.Fail(err)
	}

	listedCollections := make([]listedCollection, len(collections))
	for i, collection := range collections {
		listedCollections[i] = listedCollection{ID: collection.ID, Name: collection.Name}
	}
	listed := make([]listedType, len(types))
	for i, itemType := range types {
		ids := make([]int64, len(itemType.Collections))
		for j, collection := range itemType.Collections {
			ids[j] = collection.ID
		}
		listed[i] = listedType{
			ID:            itemType.ID,
			Name:          itemType.Name,
			Plural:        itemType.Plural,
			Icon:          itemType.Icon,
			Definition:    itemType.Definition.V,
			CollectionIDs: ids,
			ItemCounts:    counts.ByCollection(itemType.ID),
		}
	}

	return inertia.Render("ItemTypes/Index", inertia.Props{
		"place":       places.Current(r),
		"types":       listed,
		"collections": listedCollections,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[itemTypeForm]()
	if err != nil {
		return web.Fail(err)
	}

	itemTypeID, collectionID, err := actions.CreateItemType(r, form.details())
	if err == nil && collectionID != 0 {
		return web.Redirect(places.Current(r).CollectionTypePath(collectionID, itemTypeID))
	}

	return done(r, err)
}

func Update(r *web.Request) *web.Response {
	itemType, err := tenancy.FromRoute[models.ItemType](r, "item_type")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[itemTypeForm]()
	if err != nil {
		return web.Fail(err)
	}

	return done(r, actions.UpdateItemType(r, itemType.ID, form.details()))
}

func Destroy(r *web.Request) *web.Response {
	itemType, err := tenancy.FromRoute[models.ItemType](r, "item_type")
	if err != nil {
		return web.Fail(err)
	}

	err = actions.DeleteItemType(r, &itemType)
	if errors.Is(err, actions.ErrTypeInUse) {
		return web.Invalid("item_type", lang.Get(r, "This type still has items. Delete them before you delete the type."))
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "The type was deleted.")

	// Without a type, there is nothing to do but start again from the home page.
	remain, err := models.HasItemTypes(r)
	if err != nil {
		return web.Fail(err)
	}
	if !remain {
		return web.Redirect(places.Current(r).HomePath())
	}

	return web.Redirect(places.Current(r).ItemTypesPath())
}

// done answers a change: back to the list, or with what went wrong. The page says
// that it worked, with the name of the type.
func done(r *web.Request, err error) *web.Response {
	if errors.Is(err, actions.ErrTypeExists) {
		return web.Invalid("name", lang.Get(r, "This type already exists."))
	}
	if errors.Is(err, actions.ErrNotInSpace) {
		return web.Invalid("collections", lang.Get(r, "One of these collections no longer exists. Reload the page."))
	}
	if unconfirmed, ok := errors.AsType[*actions.UnconfirmedError](err); ok {
		return web.Invalid("effects", unconfirmed.Effects)
	}
	if errors.Is(err, actions.ErrTypeInUse) {
		return web.Invalid("collections", lang.Get(r, "A collection that still has items of this type can't be removed."))
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(places.Current(r).ItemTypesPath())
}
