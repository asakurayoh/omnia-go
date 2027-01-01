# How languages work

Omnia speaks English and French. This page explains, for developers, which language a page or an email is in, and where
the texts live. To add a text or a language, see [Translate Omnia](translate.md).

## The language belongs to the place

A person has no language. Each [space](spaces.md) has its own, and so does the admin: everyone who comes to a
[place](sign-in.md#places) reads it in the same language, before sign-in too. French is the default.

| Place | Where its language is | Who chooses it |
| --- | --- | --- |
| A space | `spaces.language` | A super admin, when [creating it](create-space.md), then its owner, at their [first sign-in](first-sign-in.md). After that, those who can enter it, on its **Settings** page |
| The admin, and the welcome page | `admin_settings.language` | The first super admin, at their [first sign-in](first-sign-in.md), then super admins, on the **Settings** page of the admin |

Locally, the [devtools](devtools.md#the-menu) change it too, without signing in.

`admin_settings` holds exactly one row, which its migration inserts and a check constraint keeps unique.

A new installation is in French. The other pages of this documentation quote labels in English: to see them, choose
**English** at the [first sign-in](first-sign-in.md), or later switch the admin in `/admin/settings` (**Paramètres**,
then **English**).

## The language of a request

`places.Localize`, in `places/language.go`, sets it on every web request, with `lang.WithLocale`, and
`places.Localized` returns the place that it comes from:

1. The language of the space that has the host of the request.
2. Otherwise, that of the internal space whose address starts the path, such as `/spaces/vinyl`, including a page that
   doesn't exist there.
3. Otherwise, that of the admin.

It runs before every other web middleware, so that error pages are translated too: those of Inertia, and those that the
framework draws itself from `resources/views/errors/`, such as a refused CSRF token. Answers that don't go through it,
such as a 404 error for a host that no space has, are in French: `bootstrap/app.go` sets the default language in code, so
that `APP_LOCALE` and `APP_FALLBACK_LOCALE` have no effect.

Emails follow the request that sends them, and jobs run in the language of the request that dispatched them. A sign-in
code therefore arrives in the language of its place. The email to the owner of a [new space](create-space.md) is the
exception: a request of the admin sends it, in the language of the space.

Three parts stay in English, as only developers see them: the [devtools](devtools.md), `/_components` and the console
commands. A command runs in the default language, though: one that prints messages of the framework, such as those of
the validation, must ask for them in English, as `commands/create_admin.go` does with `lang.WithLocale`.

## Where the texts are

The code holds the English texts, and `lang/fr.json` translates them, with the English text as the key, in the
[format of the framework](https://laravel.com/go). There is no `en.json`: without a translation, a text is shown as
written. Go embeds the file, and Vite bundles the same one for the React pages, so the server sends no text as a prop,
only the `locale`.

Three cases differ:

- A message that one request flashes and another page shows, such as the notification of a deleted space, is flashed in
  English and translated by the page: the two can be in different languages.
- A value that the server sends, such as a role, is an identifier that React maps to its label.
- The errors of the [first sign-in](first-sign-in.md) come from the server in English, and the dialog translates them to
  the language being chosen, which isn't yet the one of the page.
