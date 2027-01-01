# Devtools

The devtools are a menu for developers. The wrench button at the bottom right of every page, error pages included, opens
it. It only exists when `APP_ENV=local`.

| Item | Effect |
| --- | --- |
| Monitor, sun and moon buttons | Show the application in the system's color mode, in light mode or in dark mode. The browser remembers the choice |
| Components | Opens the page that shows every [interface component](ui-components.md). Missing on the subdomains and domains of spaces, where this page doesn't exist |

The menu is in `resources/js/components/devtools-menu.tsx`. Two shared props, set in `bootstrap/app.go`, control it:
`devtools` shows the menu, and `mainDomain` its link to the components.
