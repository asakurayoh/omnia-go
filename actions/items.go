package actions

import (
	"context"
	"errors"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/models"
)

// InvalidItemError means that the type refuses what was typed in its fields.
type InvalidItemError struct {
	Fields validation.Errors
}

func (e *InvalidItemError) Error() string {
	return "the type refuses the values of the item"
}

// CreateItem adds an item to a collection that accepts its type, with what someone
// typed in its fields, by their ID. When the collection doesn't accept the type, or no
// longer does, the error is a db.NotFoundError.
func CreateItem(ctx context.Context, collectionID, itemTypeID int64, typed map[string]string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		values, err := checkValues(ctx, itemTypeID, typed)
		if err != nil {
			return err
		}

		err = model.Create(ctx, &models.Item{
			CollectionID: collectionID,
			ItemTypeID:   itemTypeID,
			Values:       db.NewJSON(values),
		})
		if db.FailureOf(err) == db.ForeignKeyViolation {
			return &db.NotFoundError{Table: "collection_item_type"}
		}

		return err
	})
}

// ErrItemChanged means that an item was saved since the page that changes it opened.
var ErrItemChanged = errors.New("the item has another version by now")

// UpdateItem replaces the values of the item with what someone typed in its fields,
// by their ID. The version is the one that they saw: the error is ErrItemChanged when
// the item has another one by now.
func UpdateItem(ctx context.Context, item models.Item, version int64, typed map[string]string) error {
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

		return model.Update(ctx, &current, db.Values{"values": db.NewJSON(values), "version": version + 1})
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
