package models

import (
	"context"
	"strings"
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
	// Image and Thumbnail are the names of the files of the main image and of its small
	// copy, on the disk of the space. An item has both or none.
	Image     *string `json:"-"`
	Thumbnail *string `json:"-"`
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

// ImageNames returns the names of the files of the item, if it has an image.
func (i *Item) ImageNames() []string {
	if i.Image == nil || i.Thumbnail == nil {
		return nil
	}

	return []string{*i.Image, *i.Thumbnail}
}

// ImagesDirectory holds the files of the images, on the disk of a space.
const ImagesDirectory = "images"

// ImagePath returns the path of a file, on the disk of its space.
func ImagePath(name string) string {
	return ImagesDirectory + "/" + name
}

// imageExtensions are those of the images that rule.Image accepts.
var imageExtensions = map[string]string{
	"image/jpeg": "jpg", "image/png": "png", "image/gif": "gif", "image/bmp": "bmp", "image/webp": "webp",
}

// ImageExtension returns the extension of the files of this type.
func ImageExtension(contentType string) string {
	return imageExtensions[contentType]
}

// ImageContentType returns the type of the file, from its extension.
func ImageContentType(name string) string {
	for contentType, extension := range imageExtensions {
		if strings.HasSuffix(name, "."+extension) {
			return contentType
		}
	}

	return "application/octet-stream"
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
