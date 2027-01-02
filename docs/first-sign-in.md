# The first sign-in

An account starts without a name, and a [place](sign-in.md#places) with a language that nobody has confirmed. The first
sign-in there asks for what is missing. This page explains, for developers, who is asked what, where the answers go and
what waits for them.

## Who is asked what

A dialog on the home page of the place asks the questions. It has no close button, and Escape or a click outside does
nothing.

| Who enters | Asked |
| --- | --- |
| The owner, at their first entry in their space | Their name and the language of the space |
| An owner who has a name, in a new space of theirs | The language of that space |
| The first super admin, in the admin | Their name if missing, and the language of the admin |
| Another super admin without a name, in the admin | Their name |
| A super admin in someone else's space, or one who has a name in the admin once its language is confirmed | Nothing |

The language of a space is its owner's to confirm. A super admin often enters a space before its owner, and is asked
nothing there: the admin already has their name when they open it. An owner who is also a super admin counts as the owner.

Each question is asked until someone answers it: `places.SetupOf`, in `places/setup.go`, decides from what the database
holds.

## Where the answers go

| Answer | Column |
| --- | --- |
| Name | `users.name`, empty until given. One name for all the places of the account |
| Language of a space | `spaces.language`, and `spaces.language_confirmed` becomes true |
| Language of the admin | `admin_settings.language`, and `admin_settings.language_confirmed` becomes true |

A language is *preselected* before it is *confirmed*. A new space has the language that the super admin chose when
[creating it](create-space.md), and a new installation is in French: the dialog preselects it, and the person keeps it or
changes it. A super admin can change the language of a space in its **Settings** before the owner's first sign-in, and
so can the [devtools](devtools.md#the-menu) locally. This changes what the dialog preselects, and confirms nothing.

As soon as the other language is chosen, the dialog switches to it. The page behind keeps its language until the answers
are saved. Locally, a language chosen in the [devtools](devtools.md#the-menu) is saved at once: both switch to it.

`handlers/setups` saves the answers to the questions that are still open, and ignores the others: someone else may have
confirmed the language meanwhile. It returns the errors of the form in English, and the dialog
[translates them](languages.md#where-the-texts-are) to the language being chosen.

## What waits for the answers

`places.RequireSetup` sends every other page and action behind sign-in back to the home page, until the questions are
answered. Only sign-out still works: the dialog has its own **Sign out** button, as it covers the account menu. After
the answers, the page first asked for opens, and the browser's back button can't show the questions again.

A new route behind sign-in goes through `signedIn`, in `routes/web.go`, which adds this check.

## Change a name later

People change their name on their **Profile** page, with the **Edit** button beside it. A notification
confirms the change, and the browser's back button can't show the previous name.
