# Devtools

The devtools are a menu for developers. The wrench button at the bottom right of every page, error pages included, opens
it. It only exists when `APP_ENV=local`.

| Item | Effect |
| --- | --- |
| Monitor, sun and moon buttons | Show the application in the system's color mode, in light mode or in dark mode. The browser remembers the choice |
| Components | Opens the page that shows every [interface component](ui-components.md) |

The menu is in `resources/js/components/devtools-menu.tsx`. The `devtools` shared prop, set in `bootstrap/app.go`, tells the
frontend to show it.
