package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addImagesToItems(ctx context.Context) error {
	return schema.Alter(ctx, "items", func(table *schema.Blueprint) {
		table.String("image").Nullable()
		table.String("thumbnail").Nullable()
	})
}
