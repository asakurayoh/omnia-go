package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createAdminSignInsTable(ctx context.Context) error {
	err := schema.Create(ctx, "admin_sign_ins", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.Timestamp("created_at")
	})
	if err != nil {
		return err
	}

	// The links last a few seconds: the column can be required without a value for the old ones.
	if _, err := db.Table("sign_in_links").Delete(ctx); err != nil {
		return err
	}

	return schema.Alter(ctx, "sign_in_links", func(table *schema.Blueprint) {
		table.ForeignID("admin_sign_in_id").References("admin_sign_ins").CascadeOnDelete()
	})
}
