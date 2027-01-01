# Build a feature with Claude Code

How to have Claude Code build a feature: it shows mockups, waits for your approval, writes the code, validates it and
commits it.

## Before you start

- Start the application with `ddev start`.
- In Claude Code, choose Opus with `/model opus`: the model of your conversation plans and validates. The `implementer`
  agent, set to Sonnet, writes the code.
- For mockups and visual checks, you need Python 3.8 or later and Chromium on your computer, with Linux, macOS or WSL. On
  Linux and WSL, the tool finds the Chromium that [Playwright](https://playwright.dev/docs/browsers) installed. On macOS,
  or to use another browser, set `CHROMIUM` to its path.

## Build the feature

1. Describe what you want, after `/build-feature`:

    ```text
    /build-feature a page that lists the items of a collection
    ```

    Claude Code also starts the process by itself for a new page, a new feature or a visual choice. To avoid it, ask for
    the change to be made directly.

2. Answer its questions, if it has any.

3. If the feature is visual, look at the mockups: they show the desktop and mobile versions, in light and dark mode. Ask
   for changes until they suit you.

4. Read the plan, then approve it explicitly. Nothing is built before that.

5. Wait for its report. Before it commits, Claude Code reads the code, runs `ddev check`, tries visual changes in a
   browser and passes both reviews. It makes one commit per subject.

6. Try the result, then tell it whether to push the branch and open a pull request. The change reaches `main` once
   [its checks pass](../README.md#contributing).

## Capture a page yourself

```sh
python3 .agents/skills/build-feature/scripts/browser.py /_components --out /tmp/captures --name dialog --click "Open dialog"
```

`/tmp/captures/dialog.html` shows the four versions. Add `--help` to list the options.

## Change the process

- The steps are in `.agents/skills/build-feature/SKILL.md`. Its `description` decides when Claude Code starts by itself.
- The instructions and the model of the agent that writes the code are in `.claude/agents/implementer.md`.
