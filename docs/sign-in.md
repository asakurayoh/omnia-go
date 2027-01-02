# How sign-in works

Accounts have no password: people sign in with a code sent to their email. Super admins who are signed in to the admin
can also enter a space through [a link that works once](#the-link-that-opens-a-space). This page explains, for
developers, how the parts fit together and why. To sign in yourself, see
[Sign in to the admin](super-admins.md#sign-in-to-the-admin).

## Places

People sign in to a *place*, a part of the application with its own sign-in page. A `places.Place` holds the prefix of
its paths, and `RoleOf`, the function that returns the role of an account there. Only the admin also has a name there:
[that of a space is internal](spaces.md#what-a-space-holds). An account without a role has no access. In a space, only
the owner can sign in with a code: the other super admins [open it from the admin](#the-link-that-opens-a-space).

| Place | Prefix | Roles |
| --- | --- | --- |
| The admin, `places.Admin` | `/admin` | Super admin |
| Each internal space | `/spaces/<short name>` | Owner, or super admin for the others |
| Each space with a [host of its own](spaces.md#where-a-space-answers) | None | Owner, or super admin for the others |

The ID of a place identifies it in codes, jobs and sessions. For a space, it holds the number of its row, which is never
reused, and not its short name, which becomes free when the space is deleted. A new space therefore can't accept a code
that was sent for a deleted one.

Every place shares the same sign-in pages and the same emailed codes; its other pages are its own. In `routes/web.go`,
the `signIn` function adds the sign-in routes, and these middleware of `places/` do the rest:

- `Enter`, or `EnterInternalSpace` and `EnterSpaceOfHost` for a space, makes the place available to the handlers,
  through `places.Current`.
- `RequireAccess` checks the access on **every** request, so that losing a role takes effect at once. It sends everyone
  else to the sign-in page, then back to the page they wanted. An account without access is treated like a visitor who
  isn't signed in, and can sign in as another account. For those with access, it also
  [shares their account, and the menu of a space](navigation.md#what-the-navigation-shows-after-the-access-check), with
  the page.
- `RequireSetup`, after it, keeps people on the home page until they answer the questions of
  [their first sign-in](first-sign-in.md).
- `RedirectIfAccess` skips the sign-in pages for people who already have access.

Other middleware check the [host of the request](spaces.md#how-a-request-finds-its-space). The application refuses to
start if `APP_URL`, or `REMOTE_URL` locally, isn't a full address, such as `https://example.com`.

## The sessions

| Session | Used by |
| --- | --- |
| The one of the admin | `/admin` |
| The one of the main domain | Every internal space |
| One for each space with a subdomain or a domain | That space |

Each session holds one account at a time. Signing in or out of one changes nothing in the others, so a super admin stays
signed in to the admin while they are the owner, or nobody, in the internal spaces. One exception: signing out of the
admin [closes the spaces opened from there](#signing-out-of-the-admin).

Internal spaces share a session so that an owner goes from one of theirs to another without a new code. Signing out of
one signs out of all of them, and signing in as another account replaces the first one everywhere.

Sharing the session doesn't share the access: each space checks the role of the account. The role of super admin isn't
enough: `places.Open` writes in the session that they [opened this space](#the-link-that-opens-a-space) from the admin.
Otherwise, a super admin who signed in to a space that they own would enter all the others. Losing the role closes the
opened spaces at once.

The framework knows a single cookie for the session. In the admin, `places.SeparateAdminSession` reads and writes another
one in its place, whose name ends with `_admin` and whose path is `/admin`, so that browsers send it nowhere else. The
value of one is refused under the name of the other.

Three protections keep the sessions of the hosts apart:

- **The cookies belong to one host.** Those of the session and of its CSRF token have no `Domain`: a browser sends them
  back only to the host that set them. `bootstrap/app.go` sets this in code: `SESSION_DOMAIN` has no effect.
- **A session works on its own host only.** `places.SeparateSessions` writes the number of the space in the session, and
  ends a session that reaches another host. Whoever takes over the domain of a space receives the cookies of its
  visitors, and can't use them elsewhere. A new space on the same host doesn't inherit them either.
- **A host can't send a form to another one.** The framework's CSRF protection accepts a request from the same origin,
  or with the token of the session. Two subdomains of the same domain are different origins: don't set `AllowSameSite`.

## From the email to the session

1. The sign-in page sends the email to `signincodes.Store`, which dispatches the `SendSignInCode` job and shows the page of
   the code. It never looks up the account.
2. The job finds the place from its ID, and ends there if its space was deleted. It draws a code, stores its fingerprint
   in `sign_in_codes`, and sends the code if `Place.AllowsCode` accepts the account. It needs a queue worker, which
   `ddev start` runs.
3. The page of the code sends it to `sessions.Store`. `actions.RedeemSignInCode` checks it, deletes it, and checks the
   account again. The session then gets a new ID.

The code works in the browser that asked for it, or in any other one through [the link of its
email](#the-link-of-the-code).

The email that an owner receives [when a space is created](create-space.md) only holds the address of the space: it
signs nobody in.

Signing out ends the session and leads to the sign-in page. A super admin who [opened the space from the
admin](#the-link-that-opens-a-space) returns to `/admin` instead, even from a space that they own, and stays signed in
there.

After signing out, after signing in as another account, or after [deleting a space](delete-space.md), the browser's back
button can't show the earlier pages again, except in [a tab left open](#signing-out-of-the-admin) elsewhere.

## The link of the code

The **Continue signing in** button of the email opens the page of the code in any browser, such as that of a phone.
`signincodelinks.Show` puts the email in the session, as the sign-in page does, then redirects to that page.

- **It signs nobody in.** It doesn't hold the code, which is still needed.
- **It hides the email.** The link holds it encrypted with `APP_KEY`, because addresses end up in histories and logs.
- **It works for one place, and for 10 minutes.** An altered or expired link, or one for another place, leads to
  the sign-in page.
- **A new code doesn't cancel it.** The links of both emails open the page, where only the newest code works.

`actions/sign_in_code_links.go` creates and reads it. It leads to `APP_URL`, or to the host of the space.

## The link that opens a space

No space sees the session of the admin. The **Open** button of the admin therefore signs the super admin in there, through
a signed link that they never see:

1. The button sends a form to `signinlinks.Store`, which only super admins reach. `actions.CreateSignInLink` adds a row
   to `sign_in_links` and signs the link. The answer redirects the new tab to it, at the address of the space.
   An internal space opens on the host of the request, which can be that of [another device](remote-access.md).
   The row also holds the number of the [sign-in to the admin](#signing-out-of-the-admin) that it comes from.
2. There, `signinlinks.Show` calls `actions.RedeemSignInLink`, which checks the signature, deletes the row, and checks
   that the account is still a super admin.
3. The [session](#the-sessions) of the space gets a new ID and the account, in place of any other, and the right to enter
   this space. The tab goes at once to the home page of the space.

These protections limit what a stolen link could do:

- **It expires after 10 seconds.** The expiry counts in whole seconds, so a link can last almost one second more.
- **It works once.** A link without a row is refused, and a lock on the row makes simultaneous requests wait for each
  other. The rows are in the database rather than in the cache, which can be cleared, or separate on each server.
- **It works for one space and one account.** The row holds the number of both. The signature covers the address of the
  space, from `Space.Address`, and not the host of the request: the two can differ in their case, their port or, behind
  a proxy, their scheme. Deleting the space or the account deletes the row.
- **It stays out of sight.** It is only in the redirect: neither in the page nor in the browser's history. Its answers
  forbid caches and the `Referer` header. The application logs the path of a request without the signature. A reverse
  proxy can log it in full, but the link is used by then.

A refused link leads to the sign-in page of the space, without a reason, and leaves the current session as it is. Those
who already have access there reach the home page.

The button is a plain HTML form, and not one of Inertia, which can't follow a redirect to another host. Browsers that
don't send `Sec-Fetch-Site` need the CSRF token that the page holds. It is stale once the session changes in another
tab: `renderError`, in `bootstrap/app.go`, then leads to the list of spaces, or to the sign-in page of the admin, rather
than to an error.

## Signing out of the admin

Signing out of the admin also signs out of the spaces that were opened from there, on any host, the ones that the super
admin owns included. The admin can't reach the sessions of the other hosts, so each space checks by itself:

1. Signing in to the admin adds a row to `admin_sign_ins` and writes its number in the session of the admin.
2. The link that opens a space passes this number to the session of the space.
3. Signing out of the admin deletes the row, and with it the links not yet used.
4. At its next request, the space finds no row and ends its session. A page behind sign-in does nothing of what was
   asked, and leads to `/admin`. A sign-in page appears as usual.

The internal spaces share one session, which ends once: the first tab leads to `/admin`, and the next ones to the
sign-in page of their space.

Until its next request, a tab still shows the page that it had loaded, and its back button the earlier ones. In a space
with its own host, fully reloading the tab doesn't change that: the browser kept these pages, where nothing works
anymore.

What stays open:

- **The spaces entered with a code.** But the internal spaces share one session: opening one of them from the admin ties
  them all to it.
- **What was opened from another sign-in to the admin**, such as one on another computer.
- **The spaces opened from a session of the admin that expired.** Only signing out deletes the row: a super admin at work
  in a space doesn't lose it because the tab of the admin is idle. The row stays in the table, so signing out of a later
  sign-in doesn't close these spaces. But opening an internal space from that later sign-in closes the internal spaces
  opened before, except those that the super admin owns.

## What an answer reveals

Nobody can learn from the sign-in pages whether an email has an account or access:

- The answer, its message and its limits are the same for every email.
- The request does the same work for every email: the lookup happens later, in the job. This needs a real queue: with
  `QUEUE_CONNECTION=sync`, the job would run during the request, and its duration would reveal the accounts.
- The job stores a code for every email, even those that receive none, so that checking a wrong code takes the same time.
- A wrong, expired, used or blocked code gets a single message.

This doesn't hold when `APP_ENV=local`: the [devtools show a code](devtools.md#the-sign-in-code) only for an email that
can use it.

## The code

A code has 6 characters, with at least one letter and one digit. Characters that look alike, such as `0` and `O`, are left
out: `models/sign_in_code.go` lists those that a code can contain. People can type it in either case.

- **It is never stored.** The database keeps an HMAC of the code, with a key derived from `APP_KEY`. The job draws the code
  itself and sends the email directly, so that the code never enters the queue. A refused code isn't kept in the session
  either.
- **It works once, for one email and one place.** The fingerprint covers both. A new code replaces the old one.
- **It resists simultaneous tries.** A lock on its row makes them wait for each other.

Each job deletes the expired codes, so no scheduled task is needed.

The [devtools show the code](devtools.md#the-sign-in-code) without weakening production: their route exists only when
`APP_ENV=local`, and the application reads the code from Mailpit without storing it. It searches the emails of the
address, not a subject, which depends on the [language](languages.md) when the email was sent, and keeps the newest code
that still works.

## Limits

| Limit | Value | Where |
| --- | --- | --- |
| Lifetime of a code and of its link | 10 minutes | `models/sign_in_code.go` |
| Lifetime of a link that opens a space | 10 seconds | `models/sign_in_link.go` |
| Wrong tries before a code is blocked | 5 | `models/sign_in_code.go` |
| Codes requested for an email | 5 per 15 minutes | `handlers/signincodes/` |
| Codes requested from an IP address | 20 per 15 minutes | `handlers/signincodes/` |
| Tries from an IP address | 30 per 15 minutes | `handlers/sessions/` |

The last three come back gradually: an email can ask for one more code every 3 minutes. They count in the cache, which all
the servers must share. An IPv6 `/64` network counts as one address. Behind a proxy that the application doesn't trust,
all the visitors share the address of the proxy, and therefore its limits.
