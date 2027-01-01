# How spaces work

A space is a tenant of Omnia: a part of the application that belongs to one account, its owner. This page explains, for
developers, how spaces are stored and what keeps their data apart. To create one, see [Create a space](create-space.md).

A space can be created and listed, but not entered yet: its address answers with a 404 error.

## What a space holds

| Value | Meaning |
| --- | --- |
| Name | What people call it |
| Short name | The ID of its tenant, which appears in its address |
| Access | Where it answers. The only access is `internal`: under the main domain, at `/spaces/<short name>` |
| Owner | An account of the `users` table. One account can own several spaces |

None of them can be changed.

A short name has 1 to 63 lowercase letters, digits and single hyphens, without a hyphen at either end. It is unique, and
`models.ReservedNames`, in `models/space.go`, lists the names that the application keeps for itself.

## One database for every space

Spaces rely on [laravel-tenancy-go](https://github.com/orhan17/laravel-tenancy-go), in its `shared` mode: every tenant is
in the application's database, and none has a database or a schema of its own. The package's default is one database per
tenant, so `bootstrap/app.go` sets the mode in code: the `TENANCY_DATABASE` environment variable has no effect.

| Table | Created by | Holds |
| --- | --- | --- |
| `tenants` | The package | A row per space, whose `id` is the short name |
| `domains` | The package | Nothing yet |
| `spaces` | Omnia | The name, the access and the owner, with the tenant's ID in `tenant_id` |

Foreign keys tie a space to its tenant and to its owner. Deleting the tenant deletes the space. The database refuses to
delete an account that owns a space.

`actions.CreateSpace` creates the tenant, the account of the owner when the email has none, and the space in one
transaction: either all of them are created, or none.

## What keeps the data of spaces apart

Sharing a database means that **nothing separates the spaces by itself**. No table holds the content of a space yet. A
table that does needs:

- a `tenant_id` column
- queries through `tenancy.Query` or the `tenancy.Scope` scope, which keep the rows of the current tenant. `model.Find`,
  `model.FromRoute` and raw queries don't: use `tenancy.FromRoute` for an ID that comes from a request
- `tenancy.Fill` in the model's `Creating` hook, and `tenancy.Guard` in its `Updating` and `Deleting` hooks

The [package's documentation](https://github.com/orhan17/laravel-tenancy-go#schemas-and-single-database-tenancy) shows how.

The package doesn't check who can access a space: that is up to the application. The admin, where spaces are listed and
created, is open to [super admins](super-admins.md) only.

## The package's commands

| Command | In Omnia |
| --- | --- |
| `tenants:list` | Lists the short names |
| `tenants:migrate`, `tenants:seed` | Have nothing to run: spaces have no migrations or seeders of their own |
| `tenants:migrate-fresh` | Refused. It would drop every table of the application's database, which all the tenants share |

The refusal covers the command only. Don't call `tenancy.MigrateFresh` from code, for the same reason.
