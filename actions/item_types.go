package actions

import (
	"context"
	"errors"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ErrTypeExists means that the current space already has a type with this name,
// whatever the case.
var ErrTypeExists = errors.New("the current space already has a type with this name")

// ItemTypeDetails is what people choose about a type of item.
type ItemTypeDetails struct {
	Name       string
	Plural     string
	Icon       string
	Definition models.ItemDefinition
	// CollectionIDs are the collections that accept the type.
	CollectionIDs []int64
	// FirstCollection is the name of a collection to create for the type, when
	// the space has none. It is empty to create nothing.
	FirstCollection string
	// ConfirmedEffects is the UnconfirmedError.Effects that the person accepted.
	ConfirmedEffects string
}

// CreateItemType adds a type to the current space, after the others. It returns
// its ID and that of the first collection that accepts it, or 0 when none does.
func CreateItemType(ctx context.Context, details ItemTypeDetails) (itemTypeID, collectionID int64, err error) {
	var itemType *models.ItemType
	err = saveItemType(ctx, details, 0, func(ctx context.Context) (*models.ItemType, error) {
		itemType = &models.ItemType{
			Name:       details.Name,
			Plural:     details.Plural,
			Icon:       details.Icon,
			Definition: db.NewJSON(details.Definition),
		}

		return itemType, model.Create(ctx, itemType)
	})
	if err != nil {
		return 0, 0, err
	}

	collectionIDs, err := tenancy.Query[models.Collection](ctx).
		HasWhere("item_types", func(q *model.Builder[models.ItemType]) *model.Builder[models.ItemType] {
			return q.WhereEq("item_types.id", itemType.ID)
		}).
		Scope(models.InOrder).
		Limit(1).
		Pluck[int64](ctx, "id")
	if err != nil || len(collectionIDs) == 0 {
		return itemType.ID, 0, err
	}

	return itemType.ID, collectionIDs[0], nil
}

// UpdateItemType changes the type, and puts it in the chosen collections only. When
// its items would lose something, the error is an UnconfirmedError until the details
// confirm it.
func UpdateItemType(ctx context.Context, id int64, details ItemTypeDetails) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		itemType, err := tenancy.Query[models.ItemType](ctx).LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		old := itemType.Definition.V

		err = saveItemType(ctx, details, id, func(ctx context.Context) (*models.ItemType, error) {
			return &itemType, model.Update(ctx, &itemType, db.Values{
				"name":       details.Name,
				"plural":     details.Plural,
				"icon":       details.Icon,
				"definition": db.NewJSON(details.Definition),
			})
		})
		if err != nil {
			return err
		}

		// Last, so that people only confirm a change that nothing else refuses.
		return applyToItems(ctx, &itemType, old, details.ConfirmedEffects)
	})
}

// DeleteItemType deletes the type, unless it has items.
func DeleteItemType(ctx context.Context, itemType *models.ItemType) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		inUse, err := tenancy.Query[models.Item](ctx).WhereEq("item_type_id", itemType.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if inUse {
			return ErrTypeInUse
		}

		err = model.Delete(ctx, itemType)
		// Another request may have added an item since the check.
		if db.FailureOf(err) == db.ForeignKeyViolation {
			return ErrTypeInUse
		}

		return err
	})
}

// saveItemType writes the type and its collections in one transaction. The ID
// is the one of the type being changed, or 0.
func saveItemType(
	ctx context.Context,
	details ItemTypeDetails,
	id int64,
	save func(context.Context) (*models.ItemType, error),
) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		taken, err := tenancy.Query[models.ItemType](ctx).
			WhereRaw("lower(name) = lower(?)", details.Name).
			Where("id", "!=", id).
			Exists(ctx)
		if err != nil {
			return err
		}
		if taken {
			return ErrTypeExists
		}

		itemType, err := save(ctx)
		if err != nil {
			return err
		}

		return fileItemType(ctx, itemType, details)
	})
	// Another request may have taken the name since the check.
	if db.IsUniqueViolation(err) {
		return ErrTypeExists
	}

	return err
}

func fileItemType(ctx context.Context, itemType *models.ItemType, details ItemTypeDetails) error {
	if details.FirstCollection != "" {
		has, err := tenancy.Query[models.Collection](ctx).Exists(ctx)
		if err != nil {
			return err
		}
		if !has {
			_, err := CreateCollection(ctx, details.FirstCollection, []int64{itemType.ID})

			return err
		}
	}

	return SetCollections(ctx, itemType, details.CollectionIDs)
}
