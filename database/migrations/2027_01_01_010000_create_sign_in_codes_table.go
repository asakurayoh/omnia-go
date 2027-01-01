package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSignInCodesTable(ctx context.Context) error {
	return schema.Create(ctx, "sign_in_codes", func(table *schema.Blueprint) {
		table.ID()
		table.String("email")
		table.String("place")
		table.String("fingerprint")
		table.Integer("failed_tries")
		table.Timestamp("expires_at").Index()

		table.Unique("email", "place")
	})
}
