package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addLanguageToSpaces(ctx context.Context) error {
	return schema.Alter(ctx, "spaces", func(table *schema.Blueprint) {
		table.String("language").Default("fr")
	})
}
