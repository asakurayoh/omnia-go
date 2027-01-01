package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/places"
)

// SetLanguage changes the language of the place, and reports whether it was another one.
func SetLanguage(ctx context.Context, place places.Place, language models.Language) (bool, error) {
	return updateLanguage(ctx, place, "language", db.Values{"language": language})
}

// confirmLanguage sets the language of the place, unless someone already confirmed it.
func confirmLanguage(ctx context.Context, place places.Place, language models.Language) error {
	_, err := updateLanguage(ctx, place, "language_confirmed", db.Values{"language": language, "language_confirmed": true})

	return err
}

// updateLanguage writes the values where the place keeps its language, unless the
// column already has its new value, and reports whether it did.
func updateLanguage(ctx context.Context, place places.Place, column string, values db.Values) (bool, error) {
	var changed int64
	var err error
	if place.Space != nil {
		changed, err = model.Query[models.Space]().
			WhereEq("id", place.Space.ID).
			Where(column, "!=", values[column]).
			Update(ctx, values)
	} else {
		changed, err = model.Query[models.AdminSettings]().
			WhereEq("id", models.AdminSettingsID).
			Where(column, "!=", values[column]).
			Update(ctx, values)
	}

	return changed > 0, err
}
