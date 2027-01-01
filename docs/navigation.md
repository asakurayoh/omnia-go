# How the navigation works

Every page behind sign-in, in the admin and in the spaces, has the same navigation. This page explains, for developers,
how it is built, where its links come from, how the bar of small screens behaves, and why pages get the account only
after the access check.

## Layout

`PlaceLayout`, in `resources/js/layouts/place-layout.tsx`, draws the navigation around the content of a page. Each page
renders it with its `place` prop. It puts the links and the account menu in `NavigationLayout`, in
`navigation-layout.tsx`, which draws the column, the bar and the area of the content.

`/_components`, the [page of the interface components](ui-components.md), uses `NavigationLayout` alone, with the logo
only. It is long enough to try [the bar of small screens](#the-bar-of-small-screens).

| Screen | Navigation |
| --- | --- |
| From the `md` breakpoint | A column fixed at the left: the logo, the links, then the account menu |
| Smaller | A bar at the top: the logo, the **Menu** button and the **Your account** button, which each open a panel from the right |

The account menu of the column has the gray of the column, in light and dark mode. Other menus keep the background of
`DropdownMenuContent`.

A circle around the icon of the **Your account** button sets it apart from the **Menu** button.

The page itself scrolls, not the content area, because the bar of small screens follows the scroll of the window. The
rounded background of the content is a separate element, fixed behind it, so that its corners stay on screen.

## Where the links are

| Links | File in `resources/js/` | Used by |
| --- | --- | --- |
| **Home**, and **Spaces** in the admin | `components/nav-links.tsx` | The column and the **Menu** panel |
| **Profile**, **Settings** and **Sign out** | `lib/account-items.ts` | The account menu (`components/user-menu.tsx`) and the **Your account** panel (`components/mobile-menus.tsx`). The dialog of the [first sign-in](first-sign-in.md) also uses **Sign out** |

**Home** is marked as the current page on the home page of the place only. **Spaces** is marked on the list of spaces and
on every page under it. On the profile and settings pages, neither is marked. The **Your account** panel marks the
current page; the account menu of the column doesn't.

`NavItem`, in `components/nav-item.tsx`, draws the links of the column and the items of both panels, so that they share one
style.

The address of the list is `places.AdminSpacesPath` in Go, and `spacesPath` in `resources/js/types/place.ts`.

The home pages of the admin and of the spaces are a single page: `handlers/homes` renders `Homes/Show` for any place.
Its title is **Admin** in the admin and **Home** in a space, whose name is [internal](spaces.md#what-a-space-holds): the
browser tab then shows **Omnia** alone.

## The bar of small screens

`useHidingBar`, in `resources/js/lib/use-hiding-bar.ts`, moves the bar:

- Going down, the bar leaves with the page.
- Going back up by more than 4 pixels, it slides in entirely. With `prefers-reduced-motion`, it appears without a
  transition.
- It is visible at the top of the page, and comes back when one of its buttons receives focus.
- While it covers some of the page, it has a shadow.
- The bounce of iOS past either end of the page doesn't count as scrolling.

The hook changes the element itself rather than React state, so that scrolling renders nothing.

A panel closes when the reader selects **Close**, touches the page beside it, presses Escape, or selects one of its
items, including **Sign out** and the link to the current page.

When the window crosses the `md` breakpoint, `PlaceLayout` replaces the panels and the account menu of the column: an
open one disappears at once, without its animation.

## The signed-in account

The account menu of the column shows the name of the account, or its email until the person
[gives a name](first-sign-in.md). Both come from the shared `account` prop. `places.RequireAccess`, in
`places/access.go`, shares it once it has confirmed the access to the place.

Don't share it from `share`, in `bootstrap/app.go`, which runs on every page: sign-in pages must
[answer the same to everyone](sign-in.md#what-an-answer-reveals), including someone who is signed in without access.
