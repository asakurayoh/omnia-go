---
name: build-feature
description: Builds a feature from request to commit - questions, faithful mockups when it is visual, an approved plan, implementation by the Sonnet `implementer` agent, validation in a browser, reviews and commits. Use on your own initiative for a new page or feature, a change that spans several parts of the application, or a visual choice to make. Don't use it for a small setting, an obvious fix, a question or a change to documentation only; when unsure, offer it in one sentence.
argument-hint: '[what to build]'
---

# Build a feature

You lead the work and stay in the conversation with the user: you plan, write the prompts and validate. The `implementer`
agent writes the code. Talk to the user in their language; write everything in the repository in English.

This skill is meant for Opus. If you are another model, say so in one sentence before step 1, and suggest `/model opus`.
If the user asks to skip the process, do the work directly.

## 1. Understand

Read `AGENTS.md`, the code and the docs that the request touches. Ask only the questions whose answers change the
result, each with your suggestion. Skip this when the request is clear.

## 2. Show a mockup, when the result is visual

1. Start from a clean working tree. If it isn't, ask the user what to do with the pending changes.
2. Put temporary code in an existing page, with the project's real components, theme tokens and text in English.
3. Capture it with the [browser script](#browser-script): always desktop and mobile, in light and dark mode. Capture the
   states that matter too, such as an open menu or an error.
4. Restore the page with `git restore`, delete the files you added, and check that `git status` is clean.
5. Look at the captures yourself and fix what is wrong before you show them.
6. Show them in the conversation, or give the path of the preview page when the interface can't display images. For a
   choice, show the options side by side and recommend one.

Repeat until the user is satisfied. Mockups are yours: don't delegate them.

## 3. Plan

Present the expected behavior in steps, what could surprise the user, and the commits you intend to make, one per
subject. List files only if asked. Change nothing until the user explicitly approves the plan. An answer to a question,
or a correction, isn't an approval: update the plan and ask again.

## 4. Implement

Delegate to the `implementer` agent, with a prompt that stands on its own:

- the goal, the approved behavior and the decisions made with the user;
- the files to read first, and the existing code to imitate;
- what to build, what to test and which page of `docs/` to update;
- the traps you already know, and what to leave alone.

Give it the reasons and the constraints, not the code. For several commits, delegate one subject at a time.

Write the code yourself when a mistake would be costly and hard to see: authentication, permissions, data migrations,
concurrency, encryption.

## 5. Validate

Never rely on the agent's report alone.

1. Read the whole diff against the plan and `AGENTS.md`.
2. Run `ddev check`.
3. For anything visual, use the browser script on desktop and mobile, in light and dark mode: look at the captures,
   click through every interaction and check that the console has no error.

Fix small problems yourself. Send larger ones to the same agent, with what you saw and what you expected, then validate
again.

## 6. Commit

Follow the commit procedure of `AGENTS.md`: `ddev check`, then both reviewers until they pass. Make one commit per
subject, and check that each one passes on its own. Report what was done, what you verified and what remains open. Push
only when the user agrees.

## Browser script

`scripts/browser.py` drives the Chromium that Playwright installed on the host. It is the one tool that runs outside
DDEV: run it with the host's `python3`.

```sh
python3 ${CLAUDE_SKILL_DIR}/scripts/browser.py /_components --out <folder> --name dialog --click "Open dialog"
```

It opens the page on desktop (1280 × 800) and mobile (390 × 844), in light and dark mode, and does the steps in each of
the four. It writes one PNG per version, `<name>.png` with the four together, and `<name>.html` to preview them. It
prints the errors of the console, failed requests included, and fails if there is any. It ignores the status of the page
itself, as an error page answers with one on purpose: check it with `ddev logs` when a page looks wrong.

- Write to a temporary folder outside the repository, or to `$ORCA_CHAT_SCRATCH_DIR` when it is set.
- Steps run in the order given: `--click` (visible text or `aria-label`), `--press` (`Escape`, `Enter`, `Tab`), `--wait`
  (seconds), and `--eval` (JavaScript whose result is printed, to check a state).
- `--full` captures the whole page, not only the visible part.
- `--help` lists every option. Set `CHROMIUM` to use another browser.
