package actions

import (
	"context"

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
