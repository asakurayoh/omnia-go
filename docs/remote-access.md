# Open Omnia from another device

How to open your development copy of Omnia on your phone or another computer, at home or away, with
[Tailscale](https://tailscale.com). Only the devices that your Tailscale network allows can reach it, and changes to the
code still appear live.

`https://omnia-go.ddev.site` can't work there: on every device, that address leads to the device itself.

## Before you start

- Install Tailscale on this computer and on the other device, and sign in to the same network on both. On Windows,
  install it in Windows, not in WSL.
- In the [DNS page of Tailscale](https://login.tailscale.com/admin/dns), enable MagicDNS and HTTPS certificates. The name
  of your computer then appears in a public register of certificates.
- Find the full name of your computer, such as `my-computer.example.ts.net`, in the
  [Machines page](https://login.tailscale.com/admin/machines).

## Share the site

1. Create `.ddev/docker-compose.remote.local.yaml` with the name of your computer. Git ignores this file.

    ```yaml
    services:
      web:
        ports:
          - "127.0.0.1:18000:8000"
          - "127.0.0.1:15173:5173"
        environment:
          - REMOTE_URL=https://my-computer.example.ts.net
    ```

    `REMOTE_URL` makes the pages load their scripts and styles from that address, rather than from the DDEV one. When
    `APP_ENV=local`, it also opens the pages of the main domain there: the welcome page,
    [the admin](super-admins.md#sign-in-to-the-admin) and the internal spaces. Links in emails still lead to `APP_URL`.

2. Apply it:

    ```sh
    ddev restart
    ```

3. Share the application and Vite. On Windows, run these commands in PowerShell:

    ```sh
    tailscale serve --bg --https=443 http://localhost:18000
    tailscale serve --bg --https=5173 http://localhost:15173
    ```

4. On the other device, with Tailscale connected, open `https://my-computer.example.ts.net`. The welcome page appears.

The [spaces with a subdomain or a domain](spaces.md#where-a-space-answers) can't open on the other device: the address
of Tailscale has no subdomains. To try one there, create it with the **Internal** access.

The computer must stay on and awake, with DDEV started. Tailscale keeps sharing after a restart of the computer.

While `REMOTE_URL` is set, `https://omnia-go.ddev.site` and the subdomains and domains of the spaces also need Tailscale
to be connected on this computer.

## Stop sharing

1. Stop Tailscale from serving the two addresses:

    ```sh
    tailscale serve --https=443 off
    tailscale serve --https=5173 off
    ```

2. Delete `.ddev/docker-compose.remote.local.yaml`, then run `ddev restart`.

## Keep it private

Share with `tailscale serve`, never with `tailscale funnel` or `ddev share`: those open the site to the whole internet,
and a development copy shows technical details when an error occurs.

Any device that reaches the address can sign in as any account that has access: it only needs the email, because the
[devtools show the sign-in code](devtools.md#the-sign-in-code).
