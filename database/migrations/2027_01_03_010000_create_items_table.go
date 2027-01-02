package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createItemsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "collection_item_type", func(table *schema.Blueprint) {
		// The foreign key of items needs it.
		table.Unique("tenant_id", "collection_id", "item_type_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "items", func(table *schema.Blueprint) {
		table.ID()
		table.String("tenant_id")
		table.ForeignID("collection_id")
		table.ForeignID("item_type_id")
		table.JSONB("values")
		table.Integer("version")
		table.Timestamps()

		table.Index("tenant_id", "collection_id", "item_type_id", "id")
		table.Index("tenant_id", "item_type_id")
		table.Foreign("tenant_id").References("tenants", "id").CascadeOnDelete()
		table.Foreign("tenant_id", "collection_id").References("collections", "tenant_id", "id").CascadeOnDelete()
		// Without a cascade, a type can't be deleted nor leave a collection while items use it
		// there. "No action" looks at the end of the statement: deleting the collection, which
		// deletes its items too, goes through, where "restrict" would refuse it.
		table.Foreign("tenant_id", "collection_id", "item_type_id").
			References("collection_item_type", "tenant_id", "collection_id", "item_type_id").
			NoActionOnDelete()
	})
}
