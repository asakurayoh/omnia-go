package places

import (
	"context"

	tenancy "github.com/orhan17/laravel-tenancy-go"

	"app/models"
)

// menu is what the navigation of a space links to.
type menu struct {
	// Collections are those that accept a type: the others lead nowhere.
	Collections []menuCollection `json:"collections"`
	// CanOrganize tells whether the space has a type or a collection to manage.
	CanOrganize bool `json:"canOrganize"`
}

type menuCollection struct {
	ID    int64      `json:"id"`
	Name  string     `json:"name"`
	Types []menuType `json:"types"`
}

type menuType struct {
	models.TypeLink
	// Count is the number of items of the type in the collection.
	Count int `json:"count"`
}

// menuOf reads the menu of the space that ctx runs for: its collections and
// their types, both in order, with the numbers of items.
func menuOf(ctx context.Context) (menu, error) {
	collections, err := tenancy.Query[models.Collection](ctx).
		WithWhere("item_types", models.InOrder[models.ItemType]).
		Scope(models.InOrder).
		Get(ctx)
	if err != nil {
		return menu{}, err
	}

	counts, err := models.CountItems(ctx)
	if err != nil {
		return menu{}, err
	}

	listed := []menuCollection{}
	for _, collection := range collections {
		if len(collection.ItemTypes) == 0 {
			continue
		}
		byType := counts.ByType(collection.ID)
		types := make([]menuType, len(collection.ItemTypes))
		for i, link := range models.TypeLinks(collection.ItemTypes) {
			types[i] = menuType{TypeLink: link, Count: byType[link.ID]}
		}
		listed = append(listed, menuCollection{ID: collection.ID, Name: collection.Name, Types: types})
	}

	canOrganize := len(collections) > 0
	if !canOrganize {
		canOrganize, err = models.HasItemTypes(ctx)
	}

	return menu{Collections: listed, CanOrganize: canOrganize}, err
}
