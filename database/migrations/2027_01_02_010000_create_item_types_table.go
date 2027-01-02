package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createItemTypesTable(ctx context.Context) error {
	err := schema.Create(ctx, "item_types", func(table *schema.Blueprint) {
		table.ID()
		table.String("tenant_id")
		table.String("name")
		table.String("plural")
		table.String("icon")
		table.JSONB("definition")
		table.Integer("position")
		table.Timestamps()

		table.Foreign("tenant_id").References("tenants", "id").CascadeOnDelete()
		// The foreign keys of collection_item_type need it.
		table.Unique("tenant_id", "id")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, "create unique index item_types_tenant_id_name_unique on item_types (tenant_id, lower(name))")

	return err
}
