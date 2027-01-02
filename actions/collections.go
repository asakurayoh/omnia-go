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

// SetItemTypes makes the collection accept these types of its space, and no other.
func SetItemTypes(ctx context.Context, collection *models.Collection, typeIDs []int64) error {
	return link[models.ItemType](ctx, collection, "item_types", collection.TenantID, typeIDs)
}

// SetCollections puts the type in these collections of its space, and in no other.
func SetCollections(ctx context.Context, itemType *models.ItemType, collectionIDs []int64) error {
	return link[models.Collection](ctx, itemType, "collections", itemType.TenantID, collectionIDs)
}

// link replaces the rows of collection_item_type that the relation of the owner reads.
func link[Related, Owner any](ctx context.Context, owner *Owner, relation, tenantID string, ids []int64) error {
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

	_, err = model.SyncWith(ctx, owner, relation, links)

	return err
}
