# How the catalogue is organized

A space describes what its owner collects with item types and collections. This page explains, for developers, what they
are, how they're linked and ordered, which pages show them, and where the code is.

## Types and collections

| | Item type | Collection |
| --- | --- | --- |
| What it is | A kind of item, such as books: its name, plural, icon, fields and page layout | A group of items that belong together |
| Model | `ItemType`, in `models/item_type.go` | `Collection`, in `models/collection.go` |
| Page | `/item-types`, in the space | `/collections`, in the space |

A collection accepts any number of types, and a type can be in several collections. The table `collection_item_type`
holds these links. Deleting a collection removes its links and its items, and keeps its types.

An item, the model `Item` in `models/item.go`, has one type and is in one collection that accepts this type.
Nothing moves an item to another collection.

All three belong to one space. Before you query or write them, read
[What keeps the data of spaces apart](spaces.md#what-keeps-the-data-of-spaces-apart).

A type stores the key of its icon. `resources/js/lib/type-icons.ts` maps each key to a
[Lucide](https://lucide.dev/icons/) component and a label, and an unknown key shows the shapes icon. The server accepts
the keys of `models.TypeIcons` only, and a test fails when the two lists differ.

## What an item holds

The column `values` of `items` holds a `models.ItemValues`, as JSON: a text for each filled field, by the ID of the field.

| Kind of field | Its value |
| --- | --- |
| `text`, `long_text` | The text |
| `number` | Its digits as typed, with a point before the decimals |
| `boolean` | `true` when it's on |

An empty field, or a `boolean` that is off, has no value. The column `version` counts the changes of an item: it
starts at 1.

`ItemDefinition.Check`, in `models/item_values.go`, removes the spaces around what was typed, then accepts:

| Kind of field | Accepted |
| --- | --- |
| `text` | 255 characters at most |
| `long_text` | 20,000 characters at most |
| `number` | Up to 20 digits, then up to 10 decimals after a point, with an optional minus sign. In French, a comma works too |

It refuses an empty required field, and a value for a field that the type no longer has. It also turns `\r\n` line
breaks into `\n`: a browser sends them that way in a form that has a file.

## The image of an item

An item can have one main image, which its type names with `image_label`. It is optional:

| Limit | Value |
| --- | --- |
| Formats | JPEG, PNG, GIF, BMP or WebP, but not an animated WebP |
| Size of the file | 10 MB |
| Pixels | 60 million, and 20,000 on a side |

The dialog refuses a larger file as soon as it's chosen: the server refuses a request above 16 MiB before it can say
why.

Each image is two files, named in the columns `image` and `thumbnail` of `items`:

- The original, as uploaded. Nothing crops it, and it keeps its metadata, such as the place where a photo was taken.
- A small copy, which pages show: 800 pixels at most on its longest side, in JPEG, or in PNG when it is transparent in
  places. A JPEG photo is turned upright, and an animated GIF gives its first frame. `images/` makes the copy.

The files are on the disk of the space, which `tenancy.Storage` returns, in `images/`, under random names. They have no
public address: `handlers/itemimages` serves them at
`/collections/{collection}/item-types/{item_type}/items/{item}/images/{image}`, and checks the access at each request.

The files are deleted after the transaction commits, when the image is replaced or removed, and when the item, its
collection or [its space](spaces.md#what-deleting-a-space-removes) is deleted. A deletion that fails is reported, and
leaves files that no page shows. A save that fails deletes the files that it had written.

## Why a type with items stays where it is

Without its type, an item would be unreadable. A type that has items can't be deleted, nor leave a collection that holds
some of them:

- The pages say how many items remain, and lock the checkbox of the collection or of the type.
- `actions.DeleteItemType`, `actions.SetItemTypes` and `actions.SetCollections` refuse with `actions.ErrTypeInUse`.
- A foreign key from `items` to `collection_item_type` refuses too, for an item added at the same moment. It uses "no
  action" rather than "restrict", which would also refuse the deletion of a collection with its items.

`models.CountItems` counts the items of a space, by collection and type. The menu, the home page and the pages of types
and of collections show these numbers too.

## What changing a type does to its items

Saving a type erases, from every item, the values that its fields can't hold anymore:

- those of a deleted field
- those of a field whose kind changed, except from `text` to `long_text`, and from `number` to either of them

`actions.UpdateItemType` first refuses, with an `actions.UnconfirmedError`, and the editor shows what it says: how many
items lose the value of each field, and how many lose their title because no heading suits them anymore. To go on, the
editor sends these same sentences back in `confirmed_effects`. If they no longer match, because the items changed
meanwhile, the server refuses again with the new ones.

The type is locked during the change. `actions.CreateItem` and `actions.UpdateItem` take a shared lock on the type
before they check the values, and keep it until the item is saved. Any other code that saves an item must do the same.

## What the definition of a type holds

The column `definition` of `item_types` holds a `models.ItemDefinition`, as JSON:

| Part | What it says |
| --- | --- |
| `image_label` | The name of the main image, which every type has |
| `fields` | What to note about an item: for each field, its ID, name, kind (`text`, `long_text`, `number` or `boolean`) and whether it's required. A `boolean` field is never required |
| `headings` | The header models of the editor, called headings in the code. They name an item: the fields of a title zone and of a subtitle zone, and the condition of the model |
| `page` | The fields of the three areas of the page of an item, `wide`, `narrow` and `full`, and whether each shows its label |

In a heading, a field can come with a text before it and one after it, such as `, volume `. Their spaces count: the
`TrimStrings` middleware leaves these two values as typed, through an exception in `bootstrap/app.go`.

The browser isn't trusted: the `Rules` methods in `models/item_definition.go` refuse a definition that doesn't hold
together, such as a heading without a title or a page that names a deleted field. A type has 1 to 100 fields, whose names
are unique whatever the case, and 1 to 20 headings. The texts before and after a field have 50 characters at most.

### How a heading is chosen

The headings are in order of priority. An item uses the first one whose condition it meets: every field in `needs` is
filled. It also skips a heading whose title fields are all empty. When no heading suits an item, it is named after its
type, as in "Book without a title". `ItemDefinition.HeadingFor`, in `models/item_name.go`, makes the choice.

A heading with an empty `needs` has no condition. When its title also has a required field, it suits every item, and the
editor warns that the headings after it are never used. The editor adds a new heading before the first one without a
condition. The first field put in the title zone of that new heading becomes its condition, unless it already has one.

### How a name is written

`ItemType.NameOf` writes the filled fields of the title zone, and those of the subtitle zone, each with its texts before
and after:

- A space is added between two fields, unless what comes before ends with a space or `(`, or the text before the second
  starts with a space or a closing punctuation mark.
- The text before the first field shown loses its leading spaces and separators, such as a comma or a dash: it was
  meant to follow a field that is empty.
- A `boolean` field that is on shows its own name.
- In French, a number shows a comma before its decimals.

### Why fields have an ID

Headings and the page name a field by its ID, which the browser makes when the field is added and which never changes.
A field can therefore be renamed without leaving its headings or the page.

## The page of types

Everyone with [access to the space](spaces.md#who-can-enter-a-space) can create, change, order and delete its types.
Deleting a type removes it from the collections that accept it, and keeps the collections. A type
[with items can't be deleted](#why-a-type-with-items-stays-where-it-is). Deleting the last type of the space leads to the
home page. A name is unique in the space, whatever the case.

A creation leads to the page of the type in its first collection, in the order of the collections. A type without a
collection leads to the list of types, as does an edited type.

The editor creates a type in five steps and edits it in five tabs: definition, fields, header, page and collections. A
new type starts with the shapes icon, a main image named "Image" and a required text field, "Title", in the title zone of
its only heading.

Choosing a collection is optional:

| Collections of the space | What the editor offers for a new type |
| --- | --- |
| None | To create the first one, "My collection", with the type. A space that has one by then ignores that request |
| One | It is already checked |
| Several | None is checked |

The plural that the editor suggests follows the language of the space, in `resources/js/lib/plural.ts`.

## The page of collections

Everyone with [access to the space](spaces.md#who-can-enter-a-space) can create, change, order and delete its
collections. The dialog asks for a name, and for types, which are optional. While the space has no type, its collections
can still be renamed, ordered and deleted, but the page doesn't offer to create one. The home page offers the dialog too
while a space with types has no collection. A creation leads to [the page of the collection](#the-page-of-a-collection),
or to the list when it has no type. The first collection of a space starts with a name and every type. Before it deletes
a collection, the page says how many items go with it.

## The page of a collection

It is at `/collections/{collection}`. The [menu of a space](navigation.md#the-menu-of-a-space), its [home
page](navigation.md#the-home-pages), the page of collections and the [page of a
type](#the-page-of-a-type-in-a-collection) link to it. For each type of the collection, in order, it shows:

- the number of items, which links to the page of the type
- **Add**, which opens the dialog that adds an item, then leads to the page of the type
- the last five items added, each with the day when it was added

Changing an item doesn't bring it back to the top. The browser counts the days, in the time zone of the device:
"Added today", "Added yesterday", then the number of days, as in "Added 6 days ago", up to 30 days. After that, it shows
the date.

A collection without a type shows a link to the page of collections, where people choose its types, or to the page of
types when the space has none. Nothing on the page of a collection changes or deletes it.

## The welcome of an empty space

While a space has no type, its home page shows a welcome, as do its pages of collections and of types when it has no
collection either. The welcome is `resources/js/components/catalogue-start.tsx`: three steps, and a button that opens the
editor of the first type. With a collection but no type, the page of types shows an empty state with the button that
creates a type.

## The page of a type in a collection

The [menu of a space](navigation.md#the-menu-of-a-space) links to `/collections/{collection}/item-types/{item_type}`. It
shows the items of the type in the collection, the last one added first, by their image, title and subtitle. An item
without an [image](#the-image-of-an-item) shows the icon of its type, and an image is cropped to its frame. It gives a
404 error when the collection doesn't accept the type, or when either belongs to another space.

People choose a list or a grid. The browser remembers the choice for each type, and starts with the list. The page shows
50 items, then links to the other pages, which open at their top. Their number is in the address, as `?page=2`. A number
above the last page leads to the last one. Adding an item leads to the first page, where it comes first. Each item links
to [its page](#the-page-of-an-item).

The dialog that adds an item starts with the image, then has one input for each field. It is sent to
`/collections/{collection}/item-types/{item_type}/items`. When the server refuses an item because
the type changed, the dialog shows the new fields and keeps what was typed in those that remain.

## The page of an item

It is at `/collections/{collection}/item-types/{item_type}/items/{item}`, and gives a 404 error when the item isn't of
this type in this collection. It shows the whole image, which opens the original in a new tab, the title and the subtitle
of the item, then the fields that `page` places in the wide, narrow and full areas of the
[definition](#what-the-definition-of-a-type-holds). An empty field is hidden, except a `boolean` one, which says "Yes" or
"No". A hidden label stays readable by screen readers.

**Edit** opens the dialog that adds an item, filled with the values. It sends the version that the item had when the
dialog opened. If the item was saved since, `actions.UpdateItem` returns `actions.ErrItemChanged` and saves nothing: the
dialog keeps what was typed, and asks to copy it and start again.

In French, the page and the dialog write a number with a comma before its decimals.

**Delete** asks for confirmation, then leads back to the list.

## Order

The column `position` orders the types and the collections of a space. A new row comes last. Two rows created at once can
share a position: sort with the scope `models.InOrder`, which compares their ID next. The menu of the space and the page
of collections list the types of a collection in the order of the types.

`actions.SetOrder` saves a new order from a list of IDs. It ignores the IDs that the space doesn't have, and puts the
rows that the list misses after the others.

## Where the code is

| Part | Place |
| --- | --- |
| Routes | `space` in `routes/web.go` |
| The list of collections, the page of each one, and their creation, change and deletion | `handlers/collections/` |
| The list, and the creation, change and deletion of a type | `handlers/itemtypes/` |
| The page of a type in a collection | `handlers/collectiontypes/`, `resources/js/pages/CollectionTypes/Show.tsx` |
| The page of an item, and its addition, change and deletion | `handlers/items/`, `actions/items.go`, `resources/js/pages/Items/Show.tsx`, `resources/js/components/item-dialog.tsx` |
| How an item is shown | `resources/js/components/item-name.tsx`, `item-row.tsx` and `item-thumbnail.tsx`, `resources/js/lib/item-values.ts`, `use-item-display.ts` and `use-added-date.ts` |
| The images of items | `actions/item_images.go`, `images/`, `handlers/itemimages/` |
| The menu of a space | `places/menu.go`, `resources/js/components/nav-links.tsx` |
| The order of collections and of types | `handlers/orders/` |
| Validation of a definition | `models/item_definition.go` |
| Validation of the values of an item | `models/item_values.go` |
| Items and their counts | `models/item.go`, `models/item_name.go`, `resources/js/lib/item-counts.ts` |
| Writes in several steps | `actions/collections.go`, `actions/item_types.go`, `actions/item_type_effects.go`, `actions/order.go` |
| Pages and dialog of collections | `resources/js/pages/Collections/`, `resources/js/components/collection-dialog.tsx` and `type-count.tsx`, with the [shared dialogs and sortable list](ui-components.md#ask-before-something-is-lost) |
| Page and editor of types | `resources/js/pages/ItemTypes/Index.tsx`, `resources/js/components/type-editor/`: `draft.ts` holds what the editor changes, and `pill-board.tsx` the fields that people drag between zones |
| Tests | `tests/feature/item_types_test.go`, `tests/feature/collections_test.go`, `tests/feature/catalogue_test.go`, `tests/feature/items_test.go`, `tests/feature/item_images_test.go`, `tests/feature/navigation_test.go` |
