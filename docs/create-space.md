# Create a space

How a super admin creates a space in the admin, for someone who will own it, then opens it. To learn what a space is,
see [How spaces work](spaces.md). To delete one, see [Delete a space](delete-space.md).

## Before you start

[Sign in to the admin](super-admins.md#sign-in-to-the-admin). If your copy is already installed, update its
tables:

```sh
ddev laravel migrate
```

## Steps

1. In the admin, select **New space**.
2. Enter the **Name** of the space.
3. Enter its **Short name**, such as `vinyl`. It appears in the address of the space, shown below the form's fields, and
   can't be changed later. Capital letters become lowercase.
4. Enter the **Owner's email**. If no account has this email, one is created, without a role. An existing account stays as
   it is.
5. Select **Create and send the link**. The list of spaces shows the new one.

The owner receives an email with the address of the space. It only leads there: to sign in, they enter the same email,
then the code that they receive. Locally, [read these emails in Mailpit](installation.md#read-local-emails).

If the owner receives nothing, send them the address shown in the list: it is all they need. The space exists even when
its email can't be sent.

## Open a space

In the list of spaces, select **Open**. The space opens in a new tab, without a new code: a super admin has access to
every space.

## If the short name is refused

| Message | Fix |
| --- | --- |
| This short name is already taken | Choose another one: each space has its own |
| This short name is reserved | Choose another one: the application keeps names such as `admin` and `www` |
| Use lowercase letters, numbers and single hyphens | Remove spaces, accents and other signs, and any hyphen at the start, at the end or next to another |
| Use 63 characters or fewer | Shorten it |
