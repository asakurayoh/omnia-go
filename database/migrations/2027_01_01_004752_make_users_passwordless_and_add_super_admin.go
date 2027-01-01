package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func makeUsersPasswordless(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("super_admin").Default(false)
		table.DropColumn("name", "password")
	})
}
