// Package items shows and changes the items of a space.
package items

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
	"app/handlers/collectiontypes"
	"app/models"
	"app/places"
)

// maxImageSize is in kilobytes.
const maxImageSize = 10 << 10

type itemForm struct {
	// Values is what was typed, by the ID of the field. The type checks it. A text of
	// spaces only arrives as null, which a string would refuse.
	Values map[string]*string `json:"values"`
	// Version is the one of the item that the page showed. A new item has none.
	Version int64 `json:"version"`
	// Image is the new main image, if any.
	Image       *web.Upload `json:"image"`
	RemoveImage bool        `json:"remove_image"`
}

func (f *itemForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Image,
			rule.Image.Message("Choose a JPEG, PNG, GIF, BMP or WebP image."),
			rule.Max(maxImageSize).Message("Choose an image of 10 MB or less."),
		),
	)
}

func (f *itemForm) details() actions.ItemDetails {
	return actions.ItemDetails{Typed: f.typed(), Image: f.Image, RemoveImage: f.RemoveImage}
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

type shownItem struct {
	ID      int64             `json:"id"`
	Version int64             `json:"version"`
	Values  models.ItemValues `json:"values"`
	// Image and Thumbnail are addresses, or empty.
	Image     string `json:"image"`
	Thumbnail string `json:"thumbnail"`
	models.ItemName
}

// FromRoute returns the item of the address, with its collection and its type.
func FromRoute(r *web.Request) (models.Item, models.Collection, models.ItemType, error) {
	collection, itemType, err := collectiontypes.FromRoute(r)
	if err != nil {
		return models.Item{}, collection, itemType, err
	}
	item, err := tenancy.Query[models.Item](r).
		WhereEq("collection_id", collection.ID).
		WhereEq("item_type_id", itemType.ID).
		FromRoute(r, "item")

	return item, collection, itemType, err
}

func Show(r *web.Request) *web.Response {
	item, collection, itemType, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	name := itemType.NameOf(r, item.Values.V)
	shownCollection, shownType := collectiontypes.Shown(collection, itemType)

	head.Merge(r, head.Head{Title: name.String()})

	return inertia.Render("Items/Show", inertia.Props{
		"place":      places.Current(r),
		"collection": shownCollection,
		"type":       shownType,
		"item": shownItem{
			ID:        item.ID,
			Version:   item.Version,
			Values:    item.Values.V,
			Image:     places.Current(r).ItemImagePath(item, item.Image),
			Thumbnail: places.Current(r).ItemImagePath(item, item.Thumbnail),
			ItemName:  name,
		},
	})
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

	err = actions.CreateItem(r, collection.ID, itemType.ID, form.details())

	return done(r, err, "The item was added.", places.Current(r).CollectionTypePath(collection.ID, itemType.ID))
}

func Update(r *web.Request) *web.Response {
	item, _, _, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[itemForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.UpdateItem(r, item, form.Version, form.details())

	return done(r, err, "The changes were saved.", places.Current(r).ItemPath(item))
}

func Destroy(r *web.Request) *web.Response {
	item, collection, itemType, err := FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	err = actions.DeleteItem(r, item)

	return done(r, err, "The item was deleted.", places.Current(r).CollectionTypePath(collection.ID, itemType.ID))
}

// done answers a change: to the address with the message, or with what went wrong.
func done(r *web.Request, err error, message, address string) *web.Response {
	if invalid, ok := errors.AsType[*actions.InvalidItemError](err); ok {
		return web.InvalidErrors(invalid.Fields)
	}
	if errors.Is(err, actions.ErrImageRefused) {
		return web.Invalid("image", lang.Get(r, "This image is damaged, too large, or an animated WebP. Choose another one."))
	}
	if errors.Is(err, actions.ErrItemChanged) {
		return web.Invalid("version", lang.Get(r,
			"This item was changed elsewhere since you opened it. Copy what you typed, then close this window and start again."))
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", message)

	return web.Redirect(address)
}
