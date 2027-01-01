package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createAdminSettingsTable(ctx context.Context) error {
	err := schema.Create(ctx, "admin_settings", func(table *schema.Blueprint) {
		table.Integer("id").Primary()
		table.String("language").Default("fr")
	})
	if err != nil {
		return err
	}

	// The table holds one row, which is there from the start.
	_, err = db.Exec(ctx, "alter table admin_settings add constraint admin_settings_one_row check (id = 1)")
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, "insert into admin_settings (id) values (1)")

	return err
}
