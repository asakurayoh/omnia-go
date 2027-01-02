package actions

import (
	"context"
	"errors"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ErrNotInSpace means that an ID names a row that the current space doesn't have:
// it was deleted, or belongs to another space.
var ErrNotInSpace = errors.New("the current space has no row with this ID")

// ErrTypeInUse means that a type still has items: it can't be deleted, nor leave
// the collection that holds them.
var ErrTypeInUse = errors.New("items of this type would be left without it")

// CreateCollection adds a collection that accepts these types to the current
// space, after the others, and returns it.
func CreateCollection(ctx context.Context, name string, typeIDs []int64) (models.Collection, error) {
	collection := models.Collection{Name: name}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &collection); err != nil {
			return err
		}

		return SetItemTypes(ctx, &collection, typeIDs)
	})

	return collection, err
}

// UpdateCollection renames the collection, and makes it accept these types only.
func UpdateCollection(ctx context.Context, collection *models.Collection, name string, typeIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, collection, db.Values{"name": name}); err != nil {
			return err
		}

		return SetItemTypes(ctx, collection, typeIDs)
	})
}

// DeleteCollection deletes the collection with its items and their images. Its types
// remain.
func DeleteCollection(ctx context.Context, collection *models.Collection) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// No item can be added meanwhile, whose image would stay behind.
		if _, err := tenancy.Query[models.Collection](ctx).LockForUpdate().Find(ctx, collection.ID); err != nil {
			return err
		}
		items := tenancy.Query[models.Item](ctx).WhereEq("collection_id", collection.ID)
		if err := deleteImagesWith(ctx, items); err != nil {
			return err
		}

		return model.Delete(ctx, collection)
	})
}

// SetItemTypes makes the collection accept these types of its space, and no other.
func SetItemTypes(ctx context.Context, collection *models.Collection, typeIDs []int64) error {
	left := tenancy.Query[models.Item](ctx).WhereEq("collection_id", collection.ID).WhereNotIn("item_type_id", typeIDs)

	return link[models.ItemType](ctx, collection, "item_types", collection.TenantID, typeIDs, left)
}

// SetCollections puts the type in these collections of its space, and in no other.
func SetCollections(ctx context.Context, itemType *models.ItemType, collectionIDs []int64) error {
	left := tenancy.Query[models.Item](ctx).WhereEq("item_type_id", itemType.ID).WhereNotIn("collection_id", collectionIDs)

	return link[models.Collection](ctx, itemType, "collections", itemType.TenantID, collectionIDs, left)
}

// link replaces the rows of collection_item_type that the relation of the owner
// reads. It refuses when there are items left, those of the links to remove.
func link[Related, Owner any](
	ctx context.Context,
	owner *Owner,
	relation, tenantID string,
	ids []int64,
	left *model.Builder[models.Item],
) error {
	if err := tenancy.Guard(ctx, tenantID); err != nil {
		return err
	}

	links := make(map[int64]db.Values, len(ids))
	for _, id := range ids {
		links[id] = db.Values{"tenant_id": tenantID}
	}

	// The foreign keys refuse the others too, but with an error of the database.
	found, err := tenancy.Query[Related](ctx).WhereIn("id", ids).Count(ctx)
	if err != nil {
		return err
	}
	if int(found) != len(links) {
		return ErrNotInSpace
	}

	inUse, err := left.Exists(ctx)
	if err != nil {
		return err
	}
	if inUse {
		return ErrTypeInUse
	}

	_, err = model.SyncWith(ctx, owner, relation, links)
	// Another request may have added an item since the check.
	if db.FailureOf(err) == db.ForeignKeyViolation {
		return ErrTypeInUse
	}

	return err
}
