package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSpacesTable(ctx context.Context) error {
	return schema.Create(ctx, "spaces", func(table *schema.Blueprint) {
		table.ID()
		table.String("tenant_id").Unique()
		table.String("name")
		table.String("access")
		table.ForeignID("owner_id").Index().References("users").RestrictOnDelete()
		table.Timestamps()

		table.Foreign("tenant_id").References("tenants", "id").CascadeOnDelete()
	})
}
