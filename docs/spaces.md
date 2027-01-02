# How spaces work

A space is a tenant of Omnia: a part of the application that belongs to one account, its owner. This page explains, for
developers, where a space answers, who can enter it, how spaces are stored, what deleting one removes and what keeps
their data apart. See also [Create a space](create-space.md) and [Delete a space](delete-space.md).

## What a space holds

| Value | Meaning |
| --- | --- |
| Name | What super admins call it. It is internal: only the admin shows it. The space and its emails never do |
| Short name | The ID of its tenant, which appears in its address unless it has a domain. It is also what people type to [delete the space](delete-space.md#confirm-the-deletion) |
| Access | [Where it answers](#where-a-space-answers): `internal`, `subdomain` or `domain` |
| Domain | Its host, for the `domain` access only. Each domain belongs to one space |
| Owner | An account of the `users` table. One account can own several spaces |
| Language | The [language](languages.md) of its pages and emails: `en` or `fr`. The owner confirms it at their [first sign-in](first-sign-in.md) |

Only the language can be changed.

A short name has 1 to 63 lowercase letters, digits and single hyphens, without a hyphen at either end. It is unique, and
`models.ReservedNames`, in `models/space.go`, lists the names that the application keeps for itself, whatever the
access.

## Where a space answers

A space answers at one address only, the one of its access. For a space whose short name is `acme`, when `APP_URL` is
`https://example.com`:

| Access | Address | Its session |
| --- | --- | --- |
| `internal` | `https://example.com/spaces/acme` | [Shared](sign-in.md#the-sessions) by the internal spaces |
| `subdomain` | `https://acme.example.com` | Its own |
| `domain` | `https://collection-acme.com` | Its own |

Every other address gives a 404 error, such as `/spaces/acme` for a space that has a subdomain. The pages are the same
for the three accesses. On a host of its own, a space has them at the root: `/` is its home page and `/sign-in` its
sign-in page. The welcome page, the admin, the API and the internal spaces don't exist there.

The main domain is the host of `APP_URL`. When `APP_ENV=local`, the host of `REMOTE_URL` shows the same pages, for
[another device](remote-access.md), but has no subdomains.

`Space.Address`, in `models/space.go`, builds the full address of a space for the pages and the emails, with the scheme
and the port of `APP_URL`.

### How a request finds its space

`places.KnownHost`, in `places/hosts.go`, runs before the routes, on every request but the health check. It compares
hosts without their case, port and trailing dot:

| Host | Result |
| --- | --- |
| The main domain | The request goes on, without a query |
| A subdomain of the main domain | The space with this short name and the `subdomain` access |
| Any other | The space with this domain and the `domain` access |
| One that no space has | A 404 error on every path, static files and the API included |

It replaces the framework's `TrustHosts`, whose list of hosts is fixed when the application starts, and runs in every
environment. A forged host therefore reaches no page and starts no session. `/up` answers on any host, because the
checks of a server often use its IP address.

In `routes/web.go`, other middleware of `places/` then guard the routes:

- `MainDomain` keeps the admin, the internal spaces and, in `bootstrap/app.go`, the API off the hosts of the spaces.
- `tenancy.ByPath`, from the package, finds the tenant of an internal space by its short name. It doesn't look at the
  access: `EnterInternalSpace` refuses the spaces that aren't internal, then makes the space the current
  [place](sign-in.md#places).
- `EnterSpaceOfHost` does the same for the space that `KnownHost` found.
- `ByHost` chooses between the welcome page and the home page of a space, which share the path `/`.

## Who can enter a space

Its owner, after [signing in](sign-in.md) with a code, and the [super admins](super-admins.md), who [open it from the
admin](create-space.md#open-a-space). The application checks it on every request. Everyone else gets the sign-in page of
the space, which never says that they lack access. Its owner can also [delete it](delete-space.md) from inside, and
super admins from the admin.

## One database for every space

Spaces rely on [laravel-tenancy-go](https://github.com/orhan17/laravel-tenancy-go), in its `shared` mode: every tenant is
in the application's database, and none has a database or a schema of its own. The package's default is one database per
tenant, so `bootstrap/app.go` sets the mode in code: the `TENANCY_DATABASE` environment variable has no effect.

| Table | Created by | Holds |
| --- | --- | --- |
| `tenants` | The package | A row per space, whose `id` is the short name |
| `domains` | The package | Nothing: a space has one domain at most, in its own row |
| `spaces` | Omnia | The name, the access, the domain, the owner, the language and whether the owner [confirmed it](first-sign-in.md), with the tenant's ID in `tenant_id` |
| `item_types` | Omnia | The types of item of each space: their name, their icon, their fields and how a page shows them |
| `collections` | Omnia | The collections of each space |
| `collection_item_type` | Omnia | Which types each collection accepts |
| `items` | Omnia | The items of each space |

Foreign keys tie a space to its tenant and to its owner. Deleting the tenant deletes the space. The database refuses to
delete an account that owns a space. It also refuses a domain that another space has, or that comes with another access
than `domain`.

The package can look up a tenant by its host, but only in `domains`. Don't use its `ByDomain` and `BySubdomain`
middleware, nor `tenancy.AddDomain`.

`actions.CreateSpace` creates the tenant, the account of the owner when the email has none, and the space in one
transaction: either all of them are created, or none. The email to the owner is queued after the transaction: a failed
creation sends nothing, and a failed email doesn't undo the space.

## What deleting a space removes

| Removed | Kept |
| --- | --- |
| The space, its tenant, its types of item, its collections, its items and their images | Every account, including that of an owner who has no other space |
| The sign-in codes and links created for the space | The sessions of the admin and of the internal spaces |
| The access to its host, and [the session there](sign-in.md#the-sessions) | |

Deletion is final, and the short name and the domain are free at once.

`actions.DeleteSpace` does it in one transaction: either everything listed is removed, or nothing. It first locks the
row of the space by its number: a request that loaded the space before another one deleted it ends with a 404 error, and
leaves a newer space with the same short name.

The pages send the number of the space that they show: one that stayed open since the deletion gets a 404 error too,
rather than delete the newer space.

The foreign keys to `tenants` cascade: a table that holds the content of spaces loses the rows of the deleted one.

`tenancy.Delete` removes the rows of the tenant, and none of its files. In the `shared` mode, it drops no database,
schema or table.

The [images of the items](catalogue.md#the-image-of-an-item) are therefore deleted by `actions.DeleteSpace`, after the
transaction, one name at a time. The disk of a space is a directory named after its short name, which a newer space can
have by then: deleting the directory would delete its images.

## What keeps the data of spaces apart

Sharing a database means that **nothing separates the spaces by itself**. A table that holds the content of a space, such
as `item_types` or `collections`, needs:

- a `tenant_id` column, with a foreign key to `tenants` that [cascades deletions](#what-deleting-a-space-removes)
- queries through `tenancy.Query` or the `tenancy.Scope` scope, which keep the rows of the current tenant. `model.Find`,
  `model.FromRoute` and raw queries don't: use `tenancy.FromRoute` for an ID that comes from a request
- `tenancy.Fill` in the model's `Creating` hook, and `tenancy.Guard` in its `Updating` and `Deleting` hooks. Updates and
  deletions made by a query run no hook: start them from `tenancy.Query`
- `tenant_id` in the foreign keys between two such tables, as in `collection_item_type`: the database then refuses a
  collection that accepts the type of another space. The columns they refer to, `tenant_id` included, need a unique index

The [package's documentation](https://github.com/orhan17/laravel-tenancy-go#schemas-and-single-database-tenancy) shows
how to write the queries and the hooks.

`actions.SetItemTypes` and `actions.SetCollections` write the rows of `collection_item_type` with their `tenant_id`.
`model.Attach` and `model.Sync` leave it out, and fail.

The package doesn't check [who can enter a space](#who-can-enter-a-space): that is up to the application. Don't use its
`ScopeSessions` middleware, which ties a session to one tenant: internal spaces
[share theirs](sign-in.md#the-sessions).

## The package's commands

| Command | In Omnia |
| --- | --- |
| `tenants:list` | Lists the short names |
| `tenants:migrate`, `tenants:seed` | Have nothing to run: spaces have no migrations or seeders of their own |
| `tenants:migrate-fresh` | Refused. It would drop every table of the application's database, which all the tenants share |

The refusal covers the command only. Don't call `tenancy.MigrateFresh` from code, for the same reason.
