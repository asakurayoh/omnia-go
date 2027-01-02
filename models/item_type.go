package models

import (
	"context"
	"time"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// FieldKind is what a field of an item holds.
type FieldKind string

const (
	TextField     FieldKind = "text"
	LongTextField FieldKind = "long_text"
	NumberField   FieldKind = "number"
	BooleanField  FieldKind = "boolean"
)

// FieldKinds are all of them, in the order that people choose from.
var FieldKinds = []FieldKind{TextField, LongTextField, NumberField, BooleanField}

// TypeIcons are the icons that a type can have: the keys of typeIcons, in
// resources/js/lib/type-icons.ts.
var TypeIcons = []string{
	"shapes", "book", "film", "utensils", "sprout", "dice", "music", "gamepad", "car", "shirt",
	"wine", "camera", "wrench", "gem", "palette", "map", "users", "coins", "package", "tag",
}

// ItemType describes a kind of item of a space, such as its books. Its name is
// unique in the space, whatever the case.
type ItemType struct {
	model.Model

	ID       int64  `json:"id"`
	TenantID string `json:"-"`
	Name     string `json:"name"`
	Plural   string `json:"plural"`
	// Icon is one of TypeIcons.
	Icon       string                  `json:"icon"`
	Definition db.JSON[ItemDefinition] `json:"definition"`
	// Position orders the types of a space, in every collection.
	Position  int64     `json:"-"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`

	Collections []Collection `json:"collections,omitzero" model:"belongs_to_many"`
}

func (t *ItemType) Creating(ctx context.Context) error {
	if err := tenancy.Fill(ctx, &t.TenantID); err != nil {
		return err
	}

	return placeLast[ItemType](ctx, &t.Position)
}

func (t *ItemType) Updating(ctx context.Context, _ db.Values) error {
	return tenancy.Guard(ctx, t.TenantID)
}

func (t *ItemType) Deleting(ctx context.Context) error {
	return tenancy.Guard(ctx, t.TenantID)
}

// HasItemTypes tells whether the current space has a type, in a collection or not.
func HasItemTypes(ctx context.Context) (bool, error) {
	return tenancy.Query[ItemType](ctx).Exists(ctx)
}

// AcceptedBy keeps the types that the collection accepts.
func AcceptedBy(collectionID int64) func(*model.Builder[ItemType]) *model.Builder[ItemType] {
	return func(q *model.Builder[ItemType]) *model.Builder[ItemType] {
		return q.HasWhere("collections", func(q *model.Builder[Collection]) *model.Builder[Collection] {
			return q.WhereEq("collections.id", collectionID)
		})
	}
}

// TypeLink is what the pages show of a type that they only name, such as the menu.
type TypeLink struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Plural string `json:"plural"`
	Icon   string `json:"icon"`
}

// TypeLinks returns the links of the types, in the same order.
func TypeLinks(types []ItemType) []TypeLink {
	links := make([]TypeLink, len(types))
	for i, itemType := range types {
		links[i] = TypeLink{ID: itemType.ID, Name: itemType.Name, Plural: itemType.Plural, Icon: itemType.Icon}
	}

	return links
}

// ItemDefinition is what an item of a type holds and how its page shows it. The
// headings and the page name the fields by their ID.
type ItemDefinition struct {
	// ImageLabel names the main image, which every item can have.
	ImageLabel string      `json:"image_label"`
	Fields     []ItemField `json:"fields"`
	// Headings are in order of priority: an item uses the first one that suits it.
	Headings []ItemHeading `json:"headings"`
	Page     ItemPage      `json:"page"`
}

// ItemField is something to note about an item. Its ID never changes, so that a
// renamed field keeps the values of the items.
type ItemField struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Kind     FieldKind `json:"kind"`
	Required bool      `json:"required"`
}

// ItemHeading is a way to name an item, on its page and in the lists.
type ItemHeading struct {
	Title    []HeadingField `json:"title"`
	Subtitle []HeadingField `json:"subtitle"`
	// Needs are the fields that an item must have filled to use this heading.
	Needs []string `json:"needs"`
}

// HeadingField is a field in a heading, between two texts that go with it.
type HeadingField struct {
	FieldID string `json:"field_id"`
	Before  string `json:"before"`
	After   string `json:"after"`
	Muted   bool   `json:"muted"`
}

// ItemPage is where the page of an item shows its fields, under the heading.
type ItemPage struct {
	Wide   []PageField `json:"wide"`
	Narrow []PageField `json:"narrow"`
	Full   []PageField `json:"full"`
}

type PageField struct {
	FieldID   string `json:"field_id"`
	ShowLabel bool   `json:"show_label"`
}
