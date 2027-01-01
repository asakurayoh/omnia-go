package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"
)

// RefuseTenantsMigrateFresh replaces the command of the tenancy package. Every
// tenant shares the application's database, so that command would drop all its
// tables.
type RefuseTenantsMigrateFresh struct{}

func (*RefuseTenantsMigrateFresh) Name() string { return "tenants:migrate-fresh" }

func (*RefuseTenantsMigrateFresh) Description() string {
	return "Disabled: it would drop every table of the application's database"
}

// Flags accepts those of the package's command, so that it is refused with the
// reason rather than with a usage error.
func (*RefuseTenantsMigrateFresh) Flags(flags *flag.FlagSet) {
	flags.String("tenants", "", "Ignored")
	flags.Bool("force", false, "Ignored")
}

func (*RefuseTenantsMigrateFresh) Run(_ context.Context, c *console.Console) error {
	c.Error("Every tenant shares the application's database: this command would drop all its tables.")

	return console.Exit(1)
}
