<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="art/omnia-dark.svg">
    <img src="art/omnia-light.svg" width="150" alt="Omnia">
  </picture>
  <br>
  Manage your collection of everything.
</p>

---

*Omnia* is Latin for "all things": the application is meant to catalogue any kind of collection. It is at its very
beginning: it has a welcome page, an admin with a home page, settings and a list of spaces, where they are created and
deleted, and, in each space, a home page, settings, pages of collections and of item types, and a menu that leads to each
type in its collections, where its items are added, with an image if wanted, listed, changed and deleted. It speaks
French, the default, and English. A space lives under the main address, on a subdomain or on its own domain.

It is built with [Laravel for Go](https://laravel.com/go), which is in beta, [Inertia](https://inertiajs.com), React,
TypeScript, Tailwind CSS and PostgreSQL.

## Quick start

You need Git, Docker and [DDEV](https://ddev.com). Everything else runs in containers.

```sh
git clone https://github.com/asakurayoh/omnia-go.git
cd omnia-go
ddev start
ddev laravel key:generate
ddev laravel migrate
```

Then open <https://omnia-go.ddev.site>. If the page doesn't load, see
[Troubleshooting](docs/installation.md#troubleshooting).

## Documentation

- [Installation](docs/installation.md): install, update and back up Omnia, read local emails, run a second copy and fix
  common problems
- [Create a super admin](docs/super-admins.md): give the super admin role to an account, then sign in to the admin
- [Create a space](docs/create-space.md): choose its address, set up its domain, create it for its owner, then open it
- [Delete a space](docs/delete-space.md): delete a space for good, as its owner or a super admin
- [How spaces work](docs/spaces.md): understand where a space answers, who can enter it, how spaces are stored and
  deleted, and what keeps their data apart
- [How the catalogue is organized](docs/catalogue.md): understand item types and collections, how they're linked and
  ordered, and where the code is
- [How languages work](docs/languages.md): understand which language a page or an email is in, and where the texts live
- [Translate Omnia](docs/translate.md): add a text, a language or the new texts of the framework
- [How sign-in works](docs/sign-in.md): understand the emailed codes, the links that open a space, the sessions, and what
  protects them
- [The first sign-in](docs/first-sign-in.md): understand who is asked for a name and a language, where the answers go,
  and what waits for them
- [How the navigation works](docs/navigation.md): understand the left column, the bar of small screens, and where their
  links come from
- [Open Omnia from another device](docs/remote-access.md): see your development copy on your phone, with Tailscale
- [Build a feature with Claude Code](docs/building-features.md): go from a request to reviewed commits, with mockups
- [Devtools](docs/devtools.md): the color mode, the language, the sign-in code and links to the admin, Mailpit and
  the components, locally only
- [Interface components](docs/ui-components.md): use, add and change the shadcn/ui components

## Contributing

Read [AGENTS.md](AGENTS.md) for the commands and the conventions of the project, which apply to people and AI agents.
Run `ddev check` before you commit.

Changes reach `main` through a pull request. GitHub runs the same checks on it, and builds the frontend
(`ddev npm run build`, which `ddev check` leaves out). Both jobs, Go and Frontend, must pass before you merge.

## License

Omnia is open source, under the [MIT license](LICENSE.md).
