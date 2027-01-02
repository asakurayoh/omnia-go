# Laravel for Go Application

This is a full-stack Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), settings fixed in code such as the application name (`configure`), routes, middleware, mailers, packages, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/` — Route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/` — Request handler packages organized by resource.
- `actions/` — Domain operations called by handlers and commands, so both stay lean.
- `models/` — Database models (and `CurrentUser`).
- `images/` — Makes the small copies of the images that people add (see `docs/catalogue.md`).
- `places/` — The parts of the application that people sign in to (the admin and the spaces), and the middleware that guard their hosts and routes, and set the language of a request (see `docs/spaces.md`, `docs/sign-in.md` and `docs/first-sign-in.md`).
- `services/` — Application services built in `services.New` and accessed via `services.From(ctx)`.
- `mails/` — Emails, built with `newMessage`, which adds the logo; their views are in `resources/views/mails/` and render `mails.base`.
- `commands/` — Console commands and scheduled tasks.
- `jobs/` — Queued jobs.
- `events/` & `listeners/` — Application events and listeners.
- `database/` — Migrations, seeders, and factories.
- `resources/js/pages/` — Inertia React page components.
- `resources/js/layouts/` — Layouts shared by pages. `app-layout.tsx` surrounds every page and holds the notifications
  (see `docs/ui-components.md`), and `place-layout.tsx` draws the navigation of the pages behind sign-in
  (see `docs/navigation.md`).
- `resources/js/types/` — Types shared by pages, such as the props that several handlers send.
- `resources/js/components/` — Components shared by pages, and `type-editor/`, the editor of item types
  (see `docs/catalogue.md`).
- `resources/js/components/ui/` — Interface components from shadcn/ui, copied into the project (see `docs/ui-components.md`).
- `lang/` — `fr.json`, the French translations of the texts that Go and React write in English (see `docs/languages.md`).
- `resources/js/lib/` — Shared frontend helpers (translations, the saving of a chosen language, `cn` for class names, the color mode, the suggested short name of a space, the items of the account menu, the icons of item types, the suggested plural of a name, the saving of an order, the order of chosen IDs, the display of items as a list or a grid, the way a value of an item is written, the day when an item was added, the numbers of items and the checkboxes that they lock, the hiding of the bar of small screens, class names shared by components, the path of the current page, the width of the screen, `toast` for notifications).
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.
- `docs/` — Project documentation for developers; update it with every feature.
- `.claude/agents/` — Project subagents (`implementer`, `pre-commit-reviewer`, `docs-reviewer`).
- `.claude/settings.json` — Project Claude Code settings: a hook on `git commit` that reminds to run `ddev check` and both reviewers.
- `.github/workflows/checks.yml` — The checks that GitHub runs on pull requests and on `main`, without DDEV. It repeats the list of `.ddev/commands/web/check`, to which it adds the build of the frontend, and the versions of Node.js and PostgreSQL of `.ddev/config.yaml`: change both places together.
- `.ddev/` — The DDEV development environment: Go and the Laravel CLI (`web-build/Dockerfile`), the application's processes (`config.go.yaml`, `laravel-dev.sh`), the subdomains of the spaces (`additional_hostnames` in `config.yaml`), and the `check` and `laravel` commands (`commands/web/`).

## Commands

Everything runs in DDEV; the host only needs Docker, DDEV and Git. Never run `go`, `npm`, `node` or `laravel` on the host. The skills write these commands bare: run them with `ddev exec <command>`, `ddev npm` or `ddev laravel` too. One exception: the browser script of the `build-feature` skill, for mockups and visual checks, runs with the host's `python3` and Chromium.

- Start the application (Go server, queue worker and Vite, with automatic reload): `ddev start`, then `ddev logs -f` for its output
- Run every check that a commit must pass: `ddev check` (format, vet and tests of Go; types, format and lint of the frontend; it changes no file and prints the output of failed checks only)
- Run tests: `ddev exec go test ./...` (filter by name, e.g. `ddev exec go test ./tests/feature -run Posts`)
- Run app commands: `ddev laravel <command>` (e.g. `ddev laravel route:list`, `ddev laravel migrate`)
- Vet Go: `ddev exec go vet ./...`
- Format Go: `ddev exec gofmt -w .`
- Typecheck frontend: `ddev npm run types:check`
- Lint/format frontend: `ddev npm run check` / `ddev npm run check:fix`
- Build frontend assets: `ddev npm run build` (or `ddev npm run build:ssr` for SSR)
- Framework docs path: `ddev exec .agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` (the printed path is inside the container: read it with `ddev exec`)

## Conventions

- Everything written to this repository is in English, even when the user speaks another language.
- Commit messages follow [Conventional Commits](https://www.conventionalcommits.org): `<type>(<optional scope>): <imperative summary>`, with types `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`; mark breaking changes with `!` or a `BREAKING CHANGE:` footer.
- Never add Co-Authored-By or any other AI attribution line to commits, pull requests or any other content.
- Never commit on `main`: work on a branch, then open a pull request. Its two checks, Go and Frontend, must pass before the merge.
- Before every commit, in this order:
  1. Run `ddev check` and fix what fails, until it passes: the reviewers run no check.
  2. Run the `pre-commit-reviewer` agent (with the planned commit message) and the `docs-reviewer` agent in parallel on the pending changes. They only report.
  3. Fix what they report, then send the fixes to the same two agents (`SendMessage` in Claude Code), until both pass. When an agent can't be continued, start a new one with its findings and the list of what changed since.
  4. If anything changed since `ddev check` last passed, run it again, and send the two agents any fix that it needs. Commit once all three pass on the same changes.
- Document every change to behavior, routes, commands, configuration or environment variables in the page of `docs/` that covers it, and list each new page in `README.md`.
- Write and review all documentation (`docs/`, `README.md`, this file) with the `documentation` and `documentation-writer` skills: write for the reader, put the most useful information first, link rather than duplicate, and keep each page of `docs/` to one Diátaxis type.
- The application speaks English and French. Write every text that people read in English in the code, translate it (`useTranslate` in React, `lang.Get` or `__` in Go), and add its French translation to `lang/fr.json` (see `docs/translate.md`). The devtools, `/_components` and console commands stay in English.
- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers and console commands lean: they validate or ask, call, and respond or print. Put multi-step domain operations, transactions and external API calls in plain functions under `actions/`, and guards shared by several routes in middleware. Models don't call actions.
- Every space shares one database, and nothing separates their rows by itself: a table that holds the content of a space follows [What keeps the data of spaces apart](docs/spaces.md#what-keeps-the-data-of-spaces-apart).
- Add a route behind sign-in through `signedIn`, in `routes/web.go`: any other way skips the questions of [the first sign-in](docs/first-sign-in.md#what-waits-for-the-answers).
- Keep handlers resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself. Boot one application per test or subtest: a second one waits forever for a row that the first one locks (see `tests/tests.go`).

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `build-feature` — Building a feature from request to commit: mockups, approved plan, implementation by the `implementer` agent, validation (see `docs/building-features.md`).
- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, two-factor authentication, personal access tokens, password confirmation, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `ai-sdk` — AI agents, tools, structured output, streaming chat, conversations, embeddings, media generation, classification, and AI fakes.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.
- `documentation` — Writing READMEs, runbooks, architecture and onboarding docs; installed from `anthropics/knowledge-work-plugins`.
- `documentation-writer` — Structuring docs by the Diátaxis framework (tutorial, how-to, reference, explanation); installed from `github/awesome-copilot`.

`.claude/skills` is a single symlink to `.agents/skills`, so Claude Code sees every skill. Install new skills with the `universal` agent only, e.g. `npx skills add <source> -p -a universal`, run with `ddev exec`. Never edit the skills listed in `skills-lock.json` by hand: update them with `ddev exec npx skills update`.
