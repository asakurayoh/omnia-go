#!/usr/bin/env python3
"""Captures a page of the application on desktop and mobile, in light and dark mode, after optional steps.

Uses only the Python standard library, and Chromium through its DevTools pipe.
"""
import argparse
import base64
import fcntl
import html
import json
import os
import select
import shutil
import subprocess
import sys
import tempfile
import time
from pathlib import Path

VIEWPORTS = {"desktop": (1280, 800, False), "mobile": (390, 844, True)}
MODES = ("light", "dark")
KEYS = {"Escape": 27, "Enter": 13, "Tab": 9}
TIMEOUT = 15

FIND = """(label => {
    const visible = e => e.getClientRects().length > 0;
    const matches = [...document.querySelectorAll('a, button, input, label, summary, [role]')].filter(visible)
        .filter(e => e.ariaLabel === label || e.textContent.trim() === label);
    // The innermost: a menu whose only text is the name of its link matches too.
    const found = matches.find(e => !matches.some(other => other !== e && e.contains(other)));
    if (!found) return null;
    found.scrollIntoView({ block: 'nearest', behavior: 'instant' });
    const box = found.getBoundingClientRect();
    return [box.x + box.width / 2, box.y + box.height / 2];
})(%s)"""


class Failure(Exception):
    pass


def find_chromium():
    chosen = os.environ.get("CHROMIUM")
    if chosen:
        if not shutil.which(chosen):
            raise Failure("CHROMIUM names no program: " + chosen)
        return chosen
    cache = Path.home() / ".cache/ms-playwright"
    installed = [
        path
        for pattern in ("chromium_headless_shell-*/*/chrome-headless-shell", "chromium_headless_shell-*/*/headless_shell",
                        "chromium-*/*/chrome")
        for path in sorted(cache.glob(pattern), key=lambda p: int(p.parts[-3].rsplit("-", 1)[1]), reverse=True)
    ]
    for name in ("chromium", "chromium-browser", "google-chrome"):
        if shutil.which(name):
            installed.append(shutil.which(name))
    if not installed:
        raise Failure("Chromium not found. Install it with Playwright, or set CHROMIUM to the path of a browser.")
    return str(installed[0])


def site_url():
    try:
        out = subprocess.run(["ddev", "describe", "-j"], stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=TIMEOUT)
        return json.loads(out.stdout)["raw"]["primary_url"]
    except (OSError, ValueError, KeyError, subprocess.TimeoutExpired):
        raise Failure("DDEV gave no address. Run `ddev start` in the project, or pass --url.")


class Browser:
    def __init__(self):
        chromium = find_chromium()
        self.profile = tempfile.mkdtemp(prefix="browser-")
        self.buffer, self.last_id, self.problems, self.request_problems = b"", 0, [], []
        read_commands, self.commands = os.pipe()
        self.replies, write_replies = os.pipe()

        def connect():
            # Chromium reads commands on descriptor 3 and replies on 4. Copy above them first: they may be in use.
            commands = fcntl.fcntl(read_commands, fcntl.F_DUPFD, 20)
            replies = fcntl.fcntl(write_replies, fcntl.F_DUPFD, 20)
            os.dup2(commands, 3)
            os.dup2(replies, 4)

        self.process = subprocess.Popen(
            [chromium, "--headless", "--no-sandbox", "--ignore-certificate-errors", "--hide-scrollbars",
             "--remote-debugging-pipe", "--user-data-dir=" + self.profile],
            preexec_fn=connect, close_fds=False, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        os.close(read_commands)
        os.close(write_replies)

    def close(self):
        self.process.kill()
        self.process.wait()
        shutil.rmtree(self.profile, ignore_errors=True)

    def call(self, method, session=None, **params):
        self.last_id += 1
        message = {"id": self.last_id, "method": method, "params": params}
        if session:
            message["sessionId"] = session
        os.write(self.commands, json.dumps(message).encode() + b"\0")
        deadline = time.time() + TIMEOUT
        while time.time() < deadline:
            while b"\0" in self.buffer:
                raw, self.buffer = self.buffer.split(b"\0", 1)
                reply = json.loads(raw)
                self.note_problem(reply)
                if reply.get("id") == self.last_id:
                    if "error" in reply:
                        raise Failure("%s: %s" % (method, reply["error"]["message"]))
                    return reply["result"]
            if select.select([self.replies], [], [], 0.5)[0]:
                data = os.read(self.replies, 1 << 20)
                if not data:
                    raise Failure("Chromium stopped.")
                self.buffer += data
        raise Failure("Chromium did not answer %s." % method)

    def note_problem(self, event):
        params = event.get("params", {})
        if event.get("method") == "Runtime.exceptionThrown":
            details = params["exceptionDetails"]
            self.problems.append(details.get("exception", {}).get("description") or details["text"])
        elif event.get("method") == "Runtime.consoleAPICalled" and params["type"] in ("error", "assert"):
            self.problems.append(" ".join(str(a.get("value", a.get("description", ""))) for a in params["args"]))
        elif event.get("method") == "Log.entryAdded" and params["entry"]["level"] == "error":
            entry = params["entry"]
            text = "%s %s" % (entry["text"], entry.get("url", ""))
            self.request_problems.append((entry.get("networkRequestId"), text))


class Page:
    def __init__(self, browser, viewport, mode):
        self.browser = browser
        self.width, self.height, self.mobile = VIEWPORTS[viewport]
        # A context of its own: a color mode or a session saved by one version must not reach the next.
        self.context = browser.call("Target.createBrowserContext")["browserContextId"]
        target = browser.call("Target.createTarget", url="about:blank", browserContextId=self.context)["targetId"]
        self.session = browser.call("Target.attachToTarget", targetId=target, flatten=True)["sessionId"]
        self.call("Page.enable")
        self.call("Runtime.enable")
        self.call("Log.enable")
        self.call("Emulation.setDeviceMetricsOverride", width=self.width, height=self.height, deviceScaleFactor=2,
                  mobile=self.mobile)
        self.call("Emulation.setTouchEmulationEnabled", enabled=self.mobile)
        self.call("Emulation.setEmulatedMedia", features=[{"name": "prefers-color-scheme", "value": mode}])

    def call(self, method, **params):
        return self.browser.call(method, self.session, **params)

    def problems(self):
        # An error page answers with an error status on purpose: leave out the request of the page itself.
        requests = [text for request, text in self.browser.request_problems if request is None or request != self.document]
        return self.browser.problems + requests

    def close(self):
        self.browser.call("Target.disposeBrowserContext", browserContextId=self.context)

    def evaluate(self, expression):
        reply = self.call("Runtime.evaluate", expression=expression, returnByValue=True, awaitPromise=True)
        if "exceptionDetails" in reply:
            details = reply["exceptionDetails"]
            raise Failure("JavaScript: " + (details.get("exception", {}).get("description") or details["text"]))
        return reply["result"].get("value")

    def open(self, url):
        navigation = self.call("Page.navigate", url=url)
        if navigation.get("errorText"):
            raise Failure("%s: %s" % (url, navigation["errorText"]))
        self.document = navigation.get("loaderId")
        ready = "location.href !== 'about:blank' && document.readyState === 'complete' && document.body.innerText.trim() !== ''"
        deadline = time.time() + TIMEOUT
        while not self.evaluate(ready):
            if time.time() > deadline:
                raise Failure("%s stayed empty. Look at `ddev logs`." % url)
            time.sleep(0.2)
        self.evaluate("document.fonts.ready.then(() => true)")
        time.sleep(0.5)

    def click(self, label):
        point = self.evaluate(FIND % json.dumps(label))
        if not point:
            raise Failure('Nothing visible is named "%s".' % label)
        x, y = point
        if self.mobile:
            self.call("Input.dispatchTouchEvent", type="touchStart", touchPoints=[{"x": x, "y": y}])
            self.call("Input.dispatchTouchEvent", type="touchEnd", touchPoints=[])
        else:
            self.call("Input.dispatchMouseEvent", type="mouseMoved", x=x, y=y)
            for event in ("mousePressed", "mouseReleased"):
                self.call("Input.dispatchMouseEvent", type=event, x=x, y=y, button="left", clickCount=1)
        time.sleep(0.5)

    def press(self, key):
        if key not in KEYS:
            raise Failure("--press accepts %s." % ", ".join(KEYS))
        text = {"text": "\r"} if key == "Enter" else {}
        self.call("Input.dispatchKeyEvent", type="keyDown", key=key, code=key, windowsVirtualKeyCode=KEYS[key], **text)
        self.call("Input.dispatchKeyEvent", type="keyUp", key=key, code=key, windowsVirtualKeyCode=KEYS[key])
        time.sleep(0.5)

    def capture(self, path, full=False):
        if full:
            # Resize rather than capture beyond the viewport, which would misplace fixed elements.
            height = int(self.evaluate("Math.ceil(document.documentElement.scrollHeight)"))
            self.call("Emulation.setDeviceMetricsOverride", width=self.width, height=max(height, self.height),
                      deviceScaleFactor=2, mobile=self.mobile)
            time.sleep(0.3)
        self.evaluate("document.fonts.ready.then(() => true)")
        path.write_bytes(base64.b64decode(self.call("Page.captureScreenshot")["data"]))


def preview(name):
    """A page that shows the four versions. Image paths are relative, so that the folder can move."""
    figures = "".join(
        '<figure class="%s"><figcaption>%s, %s</figcaption><img src="%s-%s-%s.png" alt="%s, %s"></figure>'
        % (viewport, viewport.capitalize(), mode, html.escape(name), viewport, mode, viewport, mode)
        for mode in MODES for viewport in VIEWPORTS)
    return """<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>%s</title><style>
body { margin: 0; padding: 24px; background: var(--background, #fff); color: var(--foreground, #171717);
    font: 14px/1.5 var(--font-sans, system-ui, sans-serif); }
main { display: grid; grid-template-columns: 3fr 1fr; gap: 24px; align-items: start; max-width: 1400px; margin: auto; }
figure { margin: 0; } figcaption { margin-bottom: 6px; }
img { display: block; width: 100%%; box-sizing: border-box; border: 1px solid var(--border, #ddd); }
</style></head><body><main>%s</main></body></html>
""" % (html.escape(name), figures)


class Step(argparse.Action):
    """Keeps the steps in the order of the command line, across the different options."""

    def __call__(self, parser, namespace, value, option=None):
        namespace.steps = (namespace.steps or []) + [(self.dest, value)]


def parse_arguments():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("path", help="path of the page, such as /_components")
    parser.add_argument("--out", required=True, type=Path, help="folder of the captures, outside the repository")
    parser.add_argument("--name", default="page", help="start of the file names (default: page)")
    parser.add_argument("--url", help="address of the site (default: the one that DDEV gives)")
    parser.add_argument("--full", action="store_true", help="capture the whole page, not only the visible part")
    steps = parser.add_argument_group("steps, done in the order given")
    steps.add_argument("--click", action=Step, metavar="LABEL", help="click the element with this text or aria-label")
    steps.add_argument("--press", action=Step, metavar="KEY", help="press " + ", ".join(KEYS))
    steps.add_argument("--wait", action=Step, metavar="SECONDS", type=float, help="wait")
    steps.add_argument("--eval", action=Step, metavar="JS", help="print the result of a JavaScript expression")
    parser.set_defaults(steps=[])
    return parser.parse_args()


def main():
    options = parse_arguments()
    options.out.mkdir(parents=True, exist_ok=True)
    url = (options.url or site_url()).rstrip("/") + "/" + options.path.lstrip("/")
    failed = False
    browser = Browser()
    try:
        for viewport in VIEWPORTS:
            for mode in MODES:
                version = "%s-%s" % (viewport, mode)
                browser.problems, browser.request_problems = [], []
                page = Page(browser, viewport, mode)
                page.open(url)
                for step, value in options.steps:
                    if step == "wait":
                        time.sleep(value)
                    elif step == "eval":
                        print("%s: %s" % (version, json.dumps(page.evaluate(value), ensure_ascii=False)))
                    else:
                        getattr(page, step)(value)
                path = options.out / ("%s-%s.png" % (options.name, version))
                page.capture(path, options.full)
                page.close()
                for problem in page.problems():
                    failed = True
                    print("%s: console error: %s" % (version, problem), file=sys.stderr)
        preview_path = options.out / (options.name + ".html")
        preview_path.write_text(preview(options.name), encoding="utf-8")
        sheet = Page(browser, "desktop", "light")
        sheet.open(preview_path.resolve().as_uri())
        sheet.capture(options.out / (options.name + ".png"), full=True)
        print("Captures: %s" % (options.out / (options.name + ".png")))
        print("Preview: %s" % preview_path)
    finally:
        browser.close()
    return 1 if failed else 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except Failure as failure:
        sys.exit("Error: %s" % failure)
