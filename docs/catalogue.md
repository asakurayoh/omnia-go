# How the catalogue is organized

A space describes what its owner collects with item types and collections. This page explains, for developers, what they
are, how they're linked and ordered, and where the code is. Items don't exist yet.

## Types and collections

| | Item type | Collection |
| --- | --- | --- |
| What it is | A kind of item, such as books: its name, plural, icon, fields and page layout | A group of items that belong together |
| Model | `ItemType`, in `models/item_type.go` | `Collection`, in `models/collection.go` |
| Page | None yet | `/collections`, in the space |

A collection accepts one or several types, and a type can be in several collections. The table `collection_item_type`
holds these links. Deleting a collection removes its links and keeps its types.

Both belong to one space. Before you query or write them, read
[What keeps the data of spaces apart](spaces.md#what-keeps-the-data-of-spaces-apart).

A type stores the key of its icon. `resources/js/lib/type-icons.ts` maps each key to a
[Lucide](https://lucide.dev/icons/) component and a label, and an unknown key shows the shapes icon.

## The page of collections

Everyone with [access to the space](spaces.md#who-can-enter-a-space) can create, change, order and delete its
collections. The dialog asks for a name and at least one type, so the button to create a collection is hidden while the
space has no type. The first collection of a space starts with a name and every type.

## Order

The column `position` orders the types and the collections of a space. A new row comes last. Two rows created at once can
share a position: sort with the scope `models.InOrder`, which compares their ID next. The page lists the types of a
collection in the order of the types.

`actions.SetOrder` saves a new order from a list of IDs. It ignores the IDs that the space doesn't have, and puts the
rows that the list misses after the others.

## Where the code is

| Part | Place |
| --- | --- |
| Routes | `space` in `routes/web.go` |
| The list, and the creation, change and deletion of a collection | `handlers/collections/` |
| The order of collections | `handlers/collectionorder/` |
| Writes in several steps | `actions/collections.go`, `actions/order.go` |
| Page and dialog | `resources/js/pages/Collections/Index.tsx`, `resources/js/components/collection-dialog.tsx`, with the [shared dialogs and sortable list](ui-components.md#ask-before-something-is-lost) |
| Tests | `tests/feature/collections_test.go`, `tests/feature/catalogue_test.go` |
