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
	var changed int64
	var err error
	if place.Space != nil {
		changed, err = model.Query[models.Space]().
			WhereEq("id", place.Space.ID).
			Where("language", "!=", language).
			Update(ctx, db.Values{"language": language})
	} else {
		changed, err = model.Query[models.AdminSettings]().
			WhereEq("id", models.AdminSettingsID).
			Where("language", "!=", language).
			Update(ctx, db.Values{"language": language})
	}

	return changed > 0, err
}
