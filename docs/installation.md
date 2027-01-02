# Installation

How to install Omnia on your computer for development.

## Before you start

Install [Git](https://git-scm.com/downloads) and [DDEV](https://docs.ddev.com/en/stable/users/install/), with the Docker
provider that DDEV recommends for your system. Don't install Go, Node.js or PostgreSQL: they run in DDEV's containers.

## Install Omnia

1. Clone the repository:

    ```sh
    git clone https://github.com/asakurayoh/omnia-go.git
    cd omnia-go
    ```

    If you already have a copy, follow [Run a second copy](#run-a-second-copy) instead.

2. Start the containers, the Go server, the queue worker and Vite:

    ```sh
    ddev start
    ```

    The first start downloads the images and the dependencies, and compiles the application. The command can finish
    before the application is ready: `ddev logs -f` shows the progress. The site answers with a 502 error until the next
    step.

3. Create the `.env` file and its encryption key:

    ```sh
    ddev laravel key:generate
    ```

    It prints `Application key set.` The command copies `.env.example` to `.env`, then sets `APP_KEY`. The server
    restarts by itself. Git ignores `.env`: never commit it.

    Don't add `APP_NAME` or `MAIL_FROM_NAME` there: the application sets its name and the mail sender name in
    `bootstrap/app.go`.

4. Create the database tables:

    ```sh
    ddev laravel migrate
    ```

    It lists each migration, then prints how many ran.

5. Open <https://omnia-go.ddev.site>. The welcome page appears, in French: see [How languages work](languages.md).

## Update your copy

After you pull new changes, apply those to the containers, the packages and the tables:

```sh
ddev npm ci
ddev restart
ddev laravel migrate
```

If you have a second copy, first check that its `.ddev/config.local.yaml` holds all the lines of
[Run a second copy](#run-a-second-copy). Otherwise, both copies claim the subdomains of the first one.

## Check the installation

Run every check of the project:

```sh
ddev check
```

It ends with `All checks passed.`

## Read local emails

Your copy sends no real email: [Mailpit](https://mailpit.axllent.org), which DDEV runs, catches every message. To read
them, open Mailpit in your browser:

```sh
ddev mailpit
```

For a sign-in code, you don't need to: the [devtools show it](devtools.md#the-sign-in-code).

`.env` must select this mailer, as `.env.example` does. With `MAIL_MAILER=log`, the emails only appear in `ddev logs`:

```ini
MAIL_MAILER=mailpit
```

The `mailpit` mailer exists only when `APP_ENV=local`. With another value, choose another mailer, or the application
doesn't start.

## Run a second copy

Two copies can't share a folder or a DDEV project name.

1. Clone the repository into another folder:

    ```sh
    git clone https://github.com/asakurayoh/omnia-go.git omnia-go-copy
    cd omnia-go-copy
    ```

2. Before the first `ddev start`, create `.ddev/config.local.yaml` with another project name, and the subdomains that go
   with it. Git ignores this file.

    ```yaml
    override_config: true
    name: omnia-go-copy
    additional_hostnames:
        - '*.omnia-go-copy'
    ```

    `override_config` replaces the subdomains of `.ddev/config.yaml`. Without it, DDEV adds the two lists, and both
    copies claim the subdomains of the first one.

3. Follow steps 2 to 4 of [Install Omnia](#install-omnia).

4. Set the matching address in `.env`:

    ```ini
    APP_URL=https://omnia-go-copy.ddev.site
    ```

    Without this change, every page answers with a 404 error, and the links in emails lead to the first copy.

5. Open <https://omnia-go-copy.ddev.site>.

## Back up your data

A backup needs two parts, taken one after the other: the database and the
[images of the items](catalogue.md#the-image-of-an-item), which Git ignores.

1. Create a folder outside the project:

    ```sh
    mkdir -p ~/omnia-backup
    ```

2. Export the database:

    ```sh
    ddev export-db --file="$HOME/omnia-backup/database.sql.gz"
    ```

3. Copy the images. They are in `storage/app/tenants`, which exists once an item has an image, unless
   `TENANCY_STORAGE_ROOT` names another directory:

    ```sh
    tar -czf ~/omnia-backup/images.tar.gz storage/app/tenants
    ```

## Troubleshooting

| Problem | Cause | Solution |
| --- | --- | --- |
| The site answers with a 502 error | The application is still compiling, or `.env` is missing: without its `SERVER_HOST`, DDEV can't reach the server | Look at `ddev logs -f`. If `.env` is missing, run `ddev laravel key:generate` |
| Every page answers with a 404 error | The application only knows the host of `APP_URL` and those of the [spaces](spaces.md#where-a-space-answers) | Set `APP_URL` in `.env` to the address that you open |
| A subdomain answers with a 404 error that mentions DDEV | DDEV doesn't know its host | Run `ddev restart` |
| The site answers with a 500 error, and the logs say `relation "sessions" does not exist` | The database has no tables | Run `ddev laravel migrate` |
| The logs repeat `relation "jobs" does not exist` | The database has no tables | Run `ddev laravel migrate` |
| `key:generate` says that a key is already set | `.env` already has a key | Keep it. Replacing it signs out every visitor and makes encrypted data unreadable |
