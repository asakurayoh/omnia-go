package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addDomainToSpaces(ctx context.Context) error {
	err := schema.Alter(ctx, "spaces", func(table *schema.Blueprint) {
		table.String("domain").Nullable().Unique()
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, "alter table spaces add constraint spaces_domain_check check ((access = 'domain') = (domain is not null))")

	return err
}
