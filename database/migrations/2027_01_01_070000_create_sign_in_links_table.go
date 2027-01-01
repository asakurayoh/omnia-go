package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSignInLinksTable(ctx context.Context) error {
	return schema.Create(ctx, "sign_in_links", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("space_id").References("spaces").CascadeOnDelete()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.Timestamp("expires_at").Index()
	})
}
