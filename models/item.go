package models

import (
	"context"
	"time"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// ItemValues are what an item holds, by the ID of the field. An empty field has no
// entry. A number keeps the digits that were typed, with a point before the
// decimals, and a checked "yes or no" field is Checked.
type ItemValues map[string]string

// Checked is the value of a BooleanField that is on. One that is off has no entry.
const Checked = "true"

// Item is something that a space catalogues, of one of the types that its
// collection accepts.
type Item struct {
	model.Model

	ID           int64               `json:"id"`
	TenantID     string              `json:"-"`
	CollectionID int64               `json:"-"`
	ItemTypeID   int64               `json:"-"`
	Values       db.JSON[ItemValues] `json:"values"`
	// Version grows with each change, so that a page opened before it can't undo it.
	Version   int64     `json:"version"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

func (i *Item) Creating(ctx context.Context) error {
	i.Version = 1

	return tenancy.Fill(ctx, &i.TenantID)
}

func (i *Item) Updating(ctx context.Context, _ db.Values) error {
	return tenancy.Guard(ctx, i.TenantID)
}

func (i *Item) Deleting(ctx context.Context) error {
	return tenancy.Guard(ctx, i.TenantID)
}

// ItemCount is how many items of a type a collection has.
type ItemCount struct {
	CollectionID int64
	ItemTypeID   int64
	Count        int
}

// ItemCounts are those of a space. A type without items in a collection has none.
type ItemCounts []ItemCount

// CountItems counts the items of the current space.
func CountItems(ctx context.Context) (ItemCounts, error) {
	return tenancy.Query[Item](ctx).
		Select("collection_id", "item_type_id").
		SelectRaw("count(*) as count").
		GroupBy("collection_id", "item_type_id").
		Get[ItemCount](ctx)
}

// ByType returns the counts of the collection, by the ID of the type.
func (c ItemCounts) ByType(collectionID int64) map[int64]int {
	counts := map[int64]int{}
	for _, count := range c {
		if count.CollectionID == collectionID {
			counts[count.ItemTypeID] = count.Count
		}
	}

	return counts
}

// ByCollection returns the counts of the type, by the ID of the collection.
func (c ItemCounts) ByCollection(itemTypeID int64) map[int64]int {
	counts := map[int64]int{}
	for _, count := range c {
		if count.ItemTypeID == itemTypeID {
			counts[count.CollectionID] = count.Count
		}
	}

	return counts
}
