package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCollectionsTables(ctx context.Context) error {
	err := schema.Create(ctx, "collections", func(table *schema.Blueprint) {
		table.ID()
		table.String("tenant_id")
		table.String("name")
		table.Integer("position")
		table.Timestamps()

		table.Foreign("tenant_id").References("tenants", "id").CascadeOnDelete()
		// The foreign keys of collection_item_type need it.
		table.Unique("tenant_id", "id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "collection_item_type", func(table *schema.Blueprint) {
		table.String("tenant_id")
		table.ForeignID("collection_id")
		table.ForeignID("item_type_id")

		table.Primary("collection_id", "item_type_id")
		table.Index("tenant_id", "item_type_id")
		// With the tenant in both keys, a collection can't have the type of another space.
		table.Foreign("tenant_id", "collection_id").References("collections", "tenant_id", "id").CascadeOnDelete()
		table.Foreign("tenant_id", "item_type_id").References("item_types", "tenant_id", "id").CascadeOnDelete()
	})
}
