# How sign-in works

Accounts have no password: people sign in with a code sent to their email. This page explains, for developers, how the
parts fit together and why. To sign in yourself, see [Sign in to the admin](super-admins.md#sign-in-to-the-admin).

## Places

People sign in to a *place*, a part of the application with its own sign-in page. A `places.Place` holds its name, the
prefix of its paths, and `RoleOf`, the function that returns the role of an account there. An account without a role has
no access.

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
  isn't signed in, and can sign in as another account.
- `RedirectIfAccess` skips the sign-in pages for people who already have access.

Other middleware check the [host of the request](spaces.md#how-a-request-finds-its-space). The application refuses to
start if `APP_URL`, or `REMOTE_URL` locally, isn't a full address, such as `https://example.com`.

## One session for each host

The main domain has a session, and so does each space with a subdomain or a domain. Signing in or out on one host
changes nothing on the others.

The admin and the internal spaces share the session of the main domain, which holds one account at a time:

- An owner of two spaces goes from one to the other without a new code, and a super admin goes from the admin to any
  space.
- Signing out of one place signs out of all of them.
- Signing in as another account replaces the first one everywhere.

Sharing the session doesn't share the access: each place checks the role of the account.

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
   in `sign_in_codes`, and sends the code if the account has access. It needs a queue worker, which `ddev start` runs.
3. The page of the code sends it to `sessions.Store`. `actions.RedeemSignInCode` checks it, deletes it, and checks the
   access again. The session then gets a new ID.

The email that an owner receives [when a space is created](create-space.md) only holds the address of the space: it
signs nobody in.

Signing out ends the session. After it, after signing in as another account, or after
[deleting a space](delete-space.md), the browser's back button can't show the earlier pages again.

## What an answer reveals

Nobody can learn from the sign-in pages whether an email has an account or access:

- The answer, its message and its limits are the same for every email.
- The request does the same work for every email: the lookup happens later, in the job. This needs a real queue: with
  `QUEUE_CONNECTION=sync`, the job would run during the request, and its duration would reveal the accounts.
- The job stores a code for every email, even those that receive none, so that checking a wrong code takes the same time.
- A wrong, expired, used or blocked code gets a single message.

## The code

A code has 6 characters, with at least one letter and one digit. Characters that look alike, such as `0` and `O`, are left
out: `models/sign_in_code.go` lists those that a code can contain. People can type it in either case.

- **It is never stored.** The database keeps an HMAC of the code, with a key derived from `APP_KEY`. The job draws the code
  itself and sends the email directly, so that the code never enters the queue. A refused code isn't kept in the session
  either.
- **It works once, for one email and one place.** The fingerprint covers both. A new code replaces the old one.
- **It resists simultaneous tries.** A lock on its row makes them wait for each other.

Each job deletes the expired codes, so no scheduled task is needed.

## Limits

| Limit | Value | Where |
| --- | --- | --- |
| Lifetime of a code | 10 minutes | `models/sign_in_code.go` |
| Wrong tries before a code is blocked | 5 | `models/sign_in_code.go` |
| Codes requested for an email | 5 per 15 minutes | `handlers/signincodes/` |
| Codes requested from an IP address | 20 per 15 minutes | `handlers/signincodes/` |
| Tries from an IP address | 30 per 15 minutes | `handlers/sessions/` |

The last three come back gradually: an email can ask for one more code every 3 minutes. They count in the cache, which all
the servers must share. An IPv6 `/64` network counts as one address. Behind a proxy that the application doesn't trust,
all the visitors share the address of the proxy, and therefore its limits.
