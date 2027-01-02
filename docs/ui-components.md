# Interface components

How to use, add and change the interface components. The base ones come from
[shadcn/ui](https://ui.shadcn.com/docs/components), which copies their code into `resources/js/components/ui/`: the
project owns it, and you can edit it. Those built on top of them are in `resources/js/components/`.

To see every base component, open `/_components` (<https://omnia-go.ddev.site/_components>). This page only exists when
`APP_ENV=local`. It has the [navigation](navigation.md) of the pages behind sign-in, with the logo only.

## Use a component

Import it from `@/components/ui/`:

```tsx
import { Button } from '@/components/ui/button';

export function SaveButton() {
    return <Button type="submit">Save</Button>;
}
```

The components are built on [Base UI](https://base-ui.com/react/overview/quick-start), not Radix: on the shadcn/ui site,
read the Base UI version of the examples.

## Show a notification

1. Call `toast` from `@/lib/toast`, not from `sonner`:

    ```tsx
    import { toast } from '@/lib/toast';
    import { useTranslate } from '@/lib/translate';

    const t = useTranslate();

    toast.success(t('Item saved.'));
    toast.error(t('The item could not be saved.'), { description: t('Check your connection, then try again.') });
    ```

2. [Add the texts](translate.md#add-a-text) to `lang/fr.json`.

Notifications appear at the top right of the screen, four at most, in a color that depends on their type. Errors
stay until the user closes them, and loading notifications until the work ends. The others disappear after four seconds.

`AppLayout`, in `resources/js/layouts/app-layout.tsx`, holds the notifications of every page: don't render a `<Toaster />`
in a page. Inertia keeps this layout from one page to the next, so a notification stays on screen when the user changes
page. It doesn't survive a full load, such as the one that leads to another host.

To announce the result of a request that redirects:

1. In the handler, call `inertia.Flash(r, "toast", "Item saved.")` before you return the redirect. Write the message in
   English, without `lang.Get`: the page that the redirect leads to [translates it](languages.md#where-the-texts-are), and
   shows it as a success.
2. Add the message to `lang/fr.json`. Nothing checks that it is there: without it, the message appears in English.

## Ask before something is lost

To confirm a deletion, use `ConfirmDialog`, from `@/components/confirm-dialog`. Each line of its `description` is shown on
a line of its own.

To delete something, use `DeleteButton`, from `@/components/delete-button`, which asks with it, then sends the request.
With a `name`, it is the icon button of a row. Without one, it is a button that says **Delete**. It shows a refusal of
the server as a notification. When the thing can't be deleted, give the button `blocked`, and say why in `title` and
`description`: the dialog then only closes.

For a form in a dialog, use `UnsavedDialog`, from `@/components/unsaved-dialog`. It asks for confirmation before it
closes with changes, whether people use a close button, press Escape or click outside:

1. Control it with `open` and `onOpenChange`, and give it a `DialogContent` as its child. Give it the button that opens
   it as `trigger`, with the content of this button as `triggerChildren`, or leave both out and set `open` yourself.
2. In a component inside that content, call `useUnsavedChanges(changed)`, for example with the `isDirty` of `useForm`.
3. Once the changes are saved, set `open` to `false`: this closes it without asking.

`resources/js/components/collection-dialog.tsx` is an example.

Escape that cancels a drag inside the dialog doesn't close it.

## Let people order a list

Use `SortableList`, from `@/components/sortable-list`. Its rows move by dragging their handle, or with the keyboard. A
list of one item has no handle.

| Prop | Value |
| --- | --- |
| `items` | The items in order, each with an `id` |
| `label` | A function that returns the name of an item, for screen readers |
| `children` | A function that returns the content of the row of an item |
| `onReorder` | A function that receives the items in their new order |
| `className`, `itemClassName` | Optional classes of the list and of its rows |

The list doesn't keep the new order: pass it back in `items`. When the server keeps it, `useOrder`, from
`@/lib/use-order`, saves it and shows it while it's being saved. `resources/js/pages/Collections/Index.tsx` is an example.

It is built on [dnd-kit](https://dndkit.com). Its texts for screen readers are in `lang/fr.json`.

## Let people check items in a list

Use `CheckList`, from `@/components/check-list`:

| Prop | Value |
| --- | --- |
| `items` | The items in order, each with a numeric `id` |
| `checked` | The IDs of the checked items |
| `onChange` | A function that receives the IDs of the checked items, in the order of the list |
| `children` | A function that returns what the line of an item says |
| `invalid` | Optional: marks the checkboxes as invalid |
| `locked` | Optional: a function that returns why a checked item can't be unchecked, or nothing when it can |

## Show that a list is empty

Use `EmptyState`, from `@/components/empty-state`, with an `icon` and a `title`. Add a `description`, and
as its children the button that fills the list, when there is something to explain or to do.

## Split a long list into pages

Long lists have numbered pages: don't load rows as people scroll.

1. In the handler, query the rows with `Paginate`, and call `OnEachSide(1)` on the result so that the numbers fit.
   Redirect a number above the last page to the last one: deleting its only row leaves people there.
2. In the page, type the prop as `Paginated` and put `Pagination` under the list, both from `@/components/pagination`. It
   shows nothing when there is a single page.

`handlers/collectiontypes` and `resources/js/pages/CollectionTypes/Show.tsx` are an example.

## Add a component

1. Check that the component isn't already in `resources/js/components/ui/`.
2. Copy it into the project, for example the table:

    ```sh
    ddev exec npx shadcn add table
    ```

3. If the component imports `next-themes`, remove the import and the `useTheme()` call, and
   use `useColorMode()`, from `@/lib/color-mode`, instead. Then remove the package:

    ```sh
    ddev npm uninstall next-themes
    ```

4. [Translate the texts](translate.md#add-a-text) that the component holds, such as the **Close** of `dialog.tsx`.

5. Add an example of the component to `resources/js/pages/Components.tsx`.

6. Format the new files, then run the checks:

    ```sh
    ddev npm run check:fix
    ddev check
    ```

7. Review the changes with `git diff`.

## Change a component

Edit its file in `resources/js/components/ui/`. Don't run `shadcn add` with `--overwrite` on a component that you
changed: it replaces your version.

The colors and the corner radius are CSS variables in `resources/css/app.css`:

- The colors are the neutral defaults of shadcn/ui, until Omnia has its own theme. Dark mode values are in the
  `.dark` block: a script in `resources/views/app.html` sets this class from the system's light or dark mode, or from the
  mode chosen in the [devtools](devtools.md).
- `--radius` sets the rounded corners of every component. In your own code, use the classes `rounded-sm` to
  `rounded-4xl`, which follow it, not `rounded` or a fixed value such as `rounded-[8px]`.
