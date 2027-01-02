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
