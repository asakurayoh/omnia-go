# How spaces work

A space is a tenant of Omnia: a part of the application that belongs to one account, its owner. This page explains, for
developers, who can enter a space, how spaces are stored, what deleting one removes and what keeps their data apart.
See also [Create a space](create-space.md) and [Delete a space](delete-space.md).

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

## Who can enter a space

Its owner and the [super admins](super-admins.md), after [signing in](sign-in.md). The application checks it on every
request. Everyone else gets the sign-in page of the space, which never says that they lack access. Those who can enter a
space can also [delete it](delete-space.md).

An internal space answers on the host of `APP_URL` and, when `APP_ENV=local`, on the one of `REMOTE_URL`. An unknown
short name gives a 404 error, and so does a space whose access isn't `internal`.

In `routes/web.go`, these middleware run before every page under `/spaces/<short name>`, in this order:

1. `places.MainDomain` refuses the other hosts.
2. `tenancy.ByPath`, from the package, finds the tenant by its short name and makes it the current one. It doesn't look
   at the access of the space.
3. `places.EnterInternalSpace` loads the space, refuses those that aren't internal, and makes the space the current
   [place](sign-in.md#places).

`Space.Address`, in `models/space.go`, builds the full address of a space for the pages and the emails.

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
transaction: either all of them are created, or none. The email to the owner is queued after the transaction: a failed
creation sends nothing, and a failed email doesn't undo the space.

## What deleting a space removes

| Removed | Kept |
| --- | --- |
| The space and its tenant | Every account, including that of an owner who has no other space |
| The sign-in codes sent for the space | The sessions: the owner stays signed in to the main domain |

Deletion is final, and the short name is free at once.

`actions.DeleteSpace` does it in one transaction: either everything listed is removed, or nothing. It first locks the
row of the space by its number: a request that loaded the space before another one deleted it ends with a 404 error, and
leaves a newer space with the same short name.

The pages send the number of the space that they show: one that stayed open since the deletion gets a 404 error too,
rather than delete the newer space.

The foreign keys to `tenants` cascade: a table that holds the content of spaces loses the rows of the deleted one.

`tenancy.Delete` removes the rows of the tenant. In the `shared` mode, it drops no database, schema or table.

## What keeps the data of spaces apart

Sharing a database means that **nothing separates the spaces by itself**. No table holds the content of a space yet. A
table that does needs:

- a `tenant_id` column, with a foreign key to `tenants` that [cascades deletions](#what-deleting-a-space-removes)
- queries through `tenancy.Query` or the `tenancy.Scope` scope, which keep the rows of the current tenant. `model.Find`,
  `model.FromRoute` and raw queries don't: use `tenancy.FromRoute` for an ID that comes from a request
- `tenancy.Fill` in the model's `Creating` hook, and `tenancy.Guard` in its `Updating` and `Deleting` hooks

The [package's documentation](https://github.com/orhan17/laravel-tenancy-go#schemas-and-single-database-tenancy) shows how.

The package doesn't check [who can enter a space](#who-can-enter-a-space): that is up to the application. Don't use its
`ScopeSessions` middleware, which ties a session to one tenant: internal spaces
[share theirs](sign-in.md#one-session-for-the-main-domain).

## The package's commands

| Command | In Omnia |
| --- | --- |
| `tenants:list` | Lists the short names |
| `tenants:migrate`, `tenants:seed` | Have nothing to run: spaces have no migrations or seeders of their own |
| `tenants:migrate-fresh` | Refused. It would drop every table of the application's database, which all the tenants share |

The refusal covers the command only. Don't call `tenancy.MigrateFresh` from code, for the same reason.
