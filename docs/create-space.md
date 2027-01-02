# Create a space

How a super admin creates a space in the admin, for someone who will own it, then opens it. To learn what a space is,
see [How spaces work](spaces.md). To delete one, see [Delete a space](delete-space.md).

## Before you start

[Sign in to the admin](super-admins.md#sign-in-to-the-admin). If your local copy is already installed,
[update it](installation.md#update-your-copy). This page quotes the labels in English, while a new installation is in
French: to follow it word for word, [switch the admin to English](languages.md#the-language-belongs-to-the-place).

Choose the access of the space, which sets its address and can't be changed later:

| Access | Address of the space `vinyl` | To set up first |
| --- | --- | --- |
| Internal | `https://example.com/spaces/vinyl` | Nothing |
| Subdomain | `https://vinyl.example.com` | [The subdomains](#set-up-the-subdomains), once for all the spaces |
| Domain | `https://collection-vinyl.com` | [The domain](#set-up-a-domain), for each space |

A space with the **Subdomain** or **Domain** access has its own session: its owner signs in there separately.

## Steps

1. In the admin, select **Spaces**, then **New space**.
2. Enter the **Name** of the space. Only the admin shows it: the space and its emails never do.
3. Check its **Short name**, such as `vinyl`, which fills in from the name until you type another one. With the
   **Internal** and **Subdomain** accesses, it appears in the address of the space, shown below the form's fields. It
   can't be changed later. Capital letters become lowercase.
4. Choose the **Access**. For **Domain**, also enter the domain alone, such as `collection-vinyl.com`, without
   `https://`.
5. Choose the **Language of the space**: **English** or **Français**. **Français** is selected by default. Its pages and
   emails are in this [language](languages.md), whatever that of the admin. For the owner, it is only preselected: they
   confirm or change it at their [first sign-in](first-sign-in.md). Those who can enter the space can also change it in
   its **Settings**.
6. Enter the **Owner's email**. If no account has this email, one is created, without a role. An existing account stays
   as it is.
7. Select **Create and send the link**. The list of spaces shows the new one, and a notification
   confirms its creation.

The owner receives an email with the address of the space. It only leads there: to sign in, they enter the same email,
then the code that they receive. At their [first sign-in](first-sign-in.md), they're asked to finish setting up their
space. Locally, [read this email in Mailpit](installation.md#read-local-emails); the
[devtools show the code](devtools.md#the-sign-in-code).

If the owner receives nothing, send them the address shown in the list of spaces: it is all they need. The space exists
even when its email can't be sent.

## Open a space

In the admin, select **Spaces**, then **Open** beside the space. The space opens in a new tab, where you are already
signed in, whatever its access.

Unless you own the space, **Open** is the only way in: its sign-in page sends you no code, and its address leads to that
page until you open it. You can then come back to it until you sign out.

The spaces don't share the [session](sign-in.md#the-sessions) of the admin:

- If another account was signed in to the space in this browser, yours replaces it. The internal spaces share one
  session: yours replaces the other account in all of them.
- Signing out of a space that you opened leads back to the admin, where you are still signed in.
- Signing out of the admin [also signs you out](sign-in.md#signing-out-of-the-admin) of the spaces that you opened from
  there. Save your work in their tabs first.

If the sign-in page of the space appears instead, go back to the list and select **Open** again: the space must open
within 10 seconds. If the sign-in page of the admin appears, your session there has ended: sign in, then select **Open**
again.

## Set up the subdomains

Locally, DDEV already serves them: `https://vinyl.omnia-go.ddev.site` works without any setup.

On a server, do this once, for the domain of `APP_URL`:

1. In the DNS, add a wildcard record, such as `*.example.com`, that points to the server.
2. Get an HTTPS certificate that covers `*.example.com`.
3. Make the reverse proxy send these hosts to the application, with the [original host](#keep-the-original-host).

## Set up a domain

On a server, before you create the space:

1. In the DNS of the domain, add a record that points to the server.
2. Get an HTTPS certificate for the domain. The application doesn't create any.
3. Make the reverse proxy send this domain to the application, with the [original host](#keep-the-original-host).

Until the space exists, the domain shows a 404 error from the application: requests for the domain reach it. If the
error stays once the space exists, check that the proxy keeps the original host.

Locally, use a name under `ddev.site`, which already leads to your computer:

1. Add it to `.ddev/config.local.yaml`, without `.ddev.site`. Git ignores this file.

    ```yaml
    additional_hostnames:
        - collection-vinyl
    ```

    In a [second copy](installation.md#run-a-second-copy), add the name to the list that the file already has.

2. Apply it:

    ```sh
    ddev restart
    ```

3. Create the space with the domain `collection-vinyl.ddev.site`.

## Keep the original host

The application finds the space by the `Host` header, so the proxy must send the one that the visitor asked for. With
nginx, for example:

```nginx
proxy_set_header Host $host;
```

`X-Forwarded-Host` isn't enough: the application ignores it from a proxy that it doesn't trust.

## If the short name is refused

| Message | Fix |
| --- | --- |
| This short name is already taken | Choose another one: each space has its own |
| This short name is reserved | Choose another one: the application keeps names such as `admin` and `www` |
| Use lowercase letters, numbers and single hyphens | Remove spaces, accents and other signs, and any hyphen at the start, at the end or next to another |
| Use 63 characters or fewer | Shorten it |

## If the domain is refused

| Message | Fix |
| --- | --- |
| Another space already has this domain | Choose another one, or delete the other space |
| Enter only a domain | Remove `https://`, the port, the path and the final dot. An IP address or a name without a dot can't be used |
| Enter the form of this domain that starts with xn-- | Convert the name with a *Punycode* converter: `pièces.com` becomes `xn--pices-5ra.com` |
| This domain belongs to this site | For a subdomain of the main domain, choose the **Subdomain** access |
