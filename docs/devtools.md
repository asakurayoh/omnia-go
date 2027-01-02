# Devtools

The devtools are tools for developers at the bottom right of the pages, in English. They only exist when `APP_ENV=local`.

They stay above everything, such as dialogs and notifications, and work while a dialog is open without closing it.

## The menu

The wrench button of every page, error pages included, opens it. So does <kbd>Ctrl</kbd> + <kbd>.</kbd>, the only way
to reach it with the keyboard while a dialog is open.

| Item | Effect |
| --- | --- |
| Monitor, sun and moon buttons | Show the application in the system's color mode, in light mode or in dark mode. The browser remembers the choice |
| EN and FR | Change the [language](languages.md#the-language-belongs-to-the-place) of the space of the page, or that of the admin on every other page. It is the saved one: everyone reads the place in it, and its next emails are in it. Works without signing in |
| Atrium | Opens [the admin](super-admins.md#sign-in-to-the-admin), on the main domain |
| Mailpit | Opens [Mailpit](installation.md#read-local-emails) in a new tab. Missing at the [address of another device](remote-access.md), which can't reach it |
| Components | Opens the page that shows every [interface component](ui-components.md). Missing on the subdomains and domains of spaces, where this page doesn't exist |

## The sign-in code

On the page where you type a sign-in code, the code appears beside the wrench button once its email reaches Mailpit.
Select it to fill the field, then select **Sign in**. It works in the admin and in every space, so you don't have to
[read the email in Mailpit](installation.md#read-local-emails).

The button only shows a code that still works, whatever the [language](languages.md) of its email. It shows nothing when:

- the email can't [sign in with a code](sign-in.md#places) there, so none is sent;
- the code has expired, or too many wrong tries blocked it;
- `MAIL_MAILER` isn't `mailpit`;
- Mailpit doesn't answer.

## Source files

| Part | File |
| --- | --- |
| Which pages show what | `resources/js/components/devtools.tsx` |
| The menu | `resources/js/components/devtools-menu.tsx` |
| The address that saves the language, `/devtools/language` after the path of the place | `handlers/devtoolslanguages/`, with its route in `routes/web.go` |
| The button of the code | `resources/js/components/devtools-sign-in-code.tsx` |
| The address that the button asks every 1.5 seconds, `/sign-in/code/mailpit` after the path of the place | `handlers/mailpitcodes/`, with its route in `routes/web.go` |
| The search of the code in Mailpit | `actions/mailpit.go` |

The devtools are in an element of their own, beside `<body>` rather than in it: an open dialog blocks the rest of the
body.

The `devtools` shared prop, set in `bootstrap/app.go`, holds the links of the menu and the address that saves
the language of the page. It is `null` outside local, which hides the devtools. The link to Mailpit uses port 8026, the
default of DDEV: another `mailpit_https_port` breaks it.
