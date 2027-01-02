package places

import (
	"context"
	"slices"

	tenancy "github.com/orhan17/laravel-tenancy-go"

	"app/models"
)

// menu is what the navigation of a space links to.
type menu struct {
	Collections []menuCollection `json:"collections"`
	// HasTypes tells whether the space has a type, in a collection or not.
	HasTypes bool `json:"hasTypes"`
}

type menuCollection struct {
	ID    int64             `json:"id"`
	Name  string            `json:"name"`
	Types []models.TypeLink `json:"types"`
}

// menuOf reads the menu of the space that ctx runs for: its collections and
// their types, both in order.
func menuOf(ctx context.Context) (menu, error) {
	collections, err := tenancy.Query[models.Collection](ctx).
		WithWhere("item_types", models.InOrder[models.ItemType]).
		Scope(models.InOrder).
		Get(ctx)
	if err != nil {
		return menu{}, err
	}

	listed := make([]menuCollection, len(collections))
	for i, collection := range collections {
		listed[i] = menuCollection{ID: collection.ID, Name: collection.Name, Types: models.TypeLinks(collection.ItemTypes)}
	}

	// A type can be in no collection: ask only when none of them holds one.
	hasTypes := slices.ContainsFunc(listed, func(c menuCollection) bool { return len(c.Types) > 0 })
	if !hasTypes {
		hasTypes, err = tenancy.Query[models.ItemType](ctx).Exists(ctx)
	}

	return menu{Collections: listed, HasTypes: hasTypes}, err
}
