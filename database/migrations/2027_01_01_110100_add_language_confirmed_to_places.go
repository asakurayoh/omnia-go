package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addLanguageConfirmedToPlaces(ctx context.Context) error {
	for _, name := range []string{"spaces", "admin_settings"} {
		err := schema.Alter(ctx, name, func(table *schema.Blueprint) {
			table.Boolean("language_confirmed").Default(false)
		})
		if err != nil {
			return err
		}
	}

	return nil
}
