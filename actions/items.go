package actions

import (
	"context"
	"errors"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

// InvalidItemError means that the type refuses what was typed in its fields.
type InvalidItemError struct {
	Fields validation.Errors
}

func (e *InvalidItemError) Error() string {
	return "the type refuses the values of the item"
}

// ItemDetails is what people choose about an item.
type ItemDetails struct {
	// Typed is what they typed in its fields, by the ID of the field.
	Typed map[string]string
	// Image is the new main image. Without one, the item keeps its own.
	Image *web.Upload
	// RemoveImage leaves the item without an image. A new image goes before it.
	RemoveImage bool
}

// CreateItem adds an item to a collection that accepts its type. When the collection doesn't accept the type, or no
// longer does, the error is a db.NotFoundError.
func CreateItem(ctx context.Context, collectionID, itemTypeID int64, details ItemDetails) error {
	return withImage(ctx, details.Image, func(original, thumbnail *string) error {
		return createItem(ctx, details.Typed, models.Item{
			CollectionID: collectionID,
			ItemTypeID:   itemTypeID,
			Image:        original,
			Thumbnail:    thumbnail,
		})
	})
}

func createItem(ctx context.Context, typed map[string]string, item models.Item) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		values, err := checkValues(ctx, item.ItemTypeID, typed)
		if err != nil {
			return err
		}

		item.Values = db.NewJSON(values)
		err = model.Create(ctx, &item)
		if db.FailureOf(err) == db.ForeignKeyViolation {
			return &db.NotFoundError{Table: "collection_item_type"}
		}

		return err
	})
}

// ErrItemChanged means that an item was saved since the page that changes it opened.
var ErrItemChanged = errors.New("the item has another version by now")

// UpdateItem replaces the values of the item, and its image if asked. The version is
// the one that the person saw: the error is ErrItemChanged when the item has another
// one by now.
func UpdateItem(ctx context.Context, item models.Item, version int64, details ItemDetails) error {
	return withImage(ctx, details.Image, func(original, thumbnail *string) error {
		changes := db.Values{}
		if original != nil || details.RemoveImage {
			changes = db.Values{"image": original, "thumbnail": thumbnail}
		}

		return updateItem(ctx, item, version, details.Typed, changes)
	})
}

func updateItem(ctx context.Context, item models.Item, version int64, typed map[string]string, changes db.Values) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// The type first, as UpdateItemType does: the other order could lock them both out.
		values, invalid := checkValues(ctx, item.ItemTypeID, typed)
		if _, refused := errors.AsType[*InvalidItemError](invalid); invalid != nil && !refused {
			return invalid
		}

		current, err := tenancy.Query[models.Item](ctx).LockForUpdate().Find(ctx, item.ID)
		if err != nil {
			return err
		}
		if current.Version != version {
			return ErrItemChanged
		}
		if invalid != nil {
			return invalid
		}

		if _, replaced := changes["image"]; replaced {
			if err := deleteImagesAfterCommit(ctx, current.ImageNames()); err != nil {
				return err
			}
		}
		changes["values"], changes["version"] = db.NewJSON(values), version+1

		return model.Update(ctx, &current, changes)
	})
}

// DeleteItem deletes the item, and its image.
func DeleteItem(ctx context.Context, item models.Item) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := tenancy.Query[models.Item](ctx).LockForUpdate().Find(ctx, item.ID)
		if err != nil {
			return err
		}
		if err := deleteImagesAfterCommit(ctx, current.ImageNames()); err != nil {
			return err
		}

		return model.Delete(ctx, &current)
	})
}

// checkValues checks what was typed against the type as it is now. The type stays
// locked until the transaction ends, so that its fields can't change before the item
// is saved: see applyToItems.
func checkValues(ctx context.Context, itemTypeID int64, typed map[string]string) (models.ItemValues, error) {
	itemType, err := tenancy.Query[models.ItemType](ctx).SharedLock().Find(ctx, itemTypeID)
	if err != nil {
		return nil, err
	}

	values, invalid := itemType.Definition.V.Check(ctx, typed)
	if len(invalid) > 0 {
		return nil, &InvalidItemError{Fields: invalid}
	}

	return values, nil
}
