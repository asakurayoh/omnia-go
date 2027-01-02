# Create a super admin

How to give someone the super admin role, then sign in to the admin, at `/admin`. Only super admins have access to it.
They also have access to every [space](spaces.md#who-can-enter-a-space).

The pages use other names than the code and this documentation:

| Here | In English | In French |
| --- | --- | --- |
| The admin | **Omnia Atrium**, or **Atrium** | **Atrium Omnia**, or **Atrium** |
| Super admin | **Omnia admin** | **Admin Omnia** |

## Before you start

[Install Omnia](installation.md). If your copy is already installed, [update it](installation.md#update-your-copy).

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

No command or page removes the role. If you remove it in the database, the person loses access to the admin, and to the
spaces that they don't own, at their next request.

## Sign in to the admin

The admin of a new installation is in French, and this documentation quotes its labels in English.

1. Open `/admin` (<https://omnia-go.ddev.site/admin>) and enter the email of the super admin.
2. Enter the code that arrives by email. Locally, the [devtools show it](devtools.md#the-sign-in-code) at the bottom
   right of the page.
3. At your first sign-in, answer the [questions of the dialog](first-sign-in.md), then select **Finish** (**Terminer**).
   To read the admin in English, choose **English** as its language. This also changes the welcome page and the emails of
   the admin, for everyone: see [How languages work](languages.md). If the dialog doesn't ask for the language, another
   super admin chose it: you can change it in `/admin/settings`.

The code works once, for 10 minutes. If it is refused, select **Send a new code**: the old one stops working.

If no email arrives, check that the account has the role: for privacy, the page gives the same answer to every email.
The [limits of sign-in](sign-in.md#limits) can also apply. Locally, `ddev laravel cache:clear` resets their counts.

If `/admin` answers with a 404 error, open it on the domain of `APP_URL`: it doesn't exist on any other, except
[the address of another device](remote-access.md), locally.

You arrive at the home page of the admin, **Omnia Atrium**, which shows its address and your account. To see the spaces,
select **Spaces**. From that list, you can [create one](create-space.md#steps) or
[open one](create-space.md#open-a-space) without a new code.

To open your profile or sign out, use the account menu: the button with your name, at the bottom of the left column. On
a small screen, select the **Your account** button, at the top right.
