package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

// ItemType is a type with a title only. Create it in the context of its space.
var ItemType = factory.New(func(fake *factory.Faker) models.ItemType {
	name := fake.Unique().Word()

	return models.ItemType{
		Name:   name,
		Plural: name + "s",
		Icon:   "shapes",
		Definition: db.NewJSON(models.ItemDefinition{
			ImageLabel: "Image",
			Fields:     []models.ItemField{{ID: "title", Name: "Title", Kind: models.TextField, Required: true}},
			Headings:   []models.ItemHeading{{Title: []models.HeadingField{{FieldID: "title"}}}},
		}),
	}
})

// Collection is an empty collection. Create it in the context of its space.
var Collection = factory.New(func(fake *factory.Faker) models.Collection {
	return models.Collection{Name: fake.Word()}
})

// Item is an item of a type that has the fields of ItemType, without its type and
// its collection: give it both. Create it in the context of its space.
var Item = factory.New(func(fake *factory.Faker) models.Item {
	return models.Item{Values: db.NewJSON(models.ItemValues{"title": fake.Word()})}
})
