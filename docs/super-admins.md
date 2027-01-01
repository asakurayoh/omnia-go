# Create a super admin

How to give someone the super admin role. No page uses this role yet, and there is no page to sign in.

## Before you start

[Install Omnia](installation.md). If your copy is already installed, run `ddev laravel migrate` to bring its tables up to
date.

## Give the role

Run this command with the person's email:

```sh
ddev laravel admin:create marie@example.com
```

The command prints what it did:

| Account with this email | Result | Message |
| --- | --- | --- |
| None | Creates the account, with the role | `Created the super admin marie@example.com.` |
| Exists, without the role | Gives it the role and changes nothing else | `The existing account marie@example.com is now a super admin.` |
| Already a super admin | Changes nothing | `marie@example.com is already a super admin.` |

If the email isn't valid, the command says so, changes nothing and exits with status 1.

The command never asks for a password: accounts have none. Each email has a single account, and capital letters don't
count: `Marie@Example.com` and `marie@example.com` are the same account.

No command or page removes the role.
