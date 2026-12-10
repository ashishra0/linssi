# MCP reference

Linssi's MCP server, `linssi mcp`, has one tool: `capture`. This page covers every parameter, the steps it can run, sessions, and what a call returns.

- [Connect](#connect)
- [Parameters](#parameters)
- [Steps](#steps)
- [Sessions](#sessions)
- [What comes back](#what-comes-back)
- [Recipes](#recipes)

## Connect

The server is `linssi mcp`, over stdio. With Node.js 18 or later you can skip installing linssi and run it from npm: use `npx -y linssi mcp` wherever this page says `linssi mcp` (in JSON configs, `"command": "npx", "args": ["-y", "linssi", "mcp"]`).

**Claude Code**

```
claude mcp add linssi -- linssi mcp
```

**Codex**

```
codex mcp add linssi -- linssi mcp
```

**Cursor** (`~/.cursor/mcp.json`), **Windsurf** (`~/.codeium/windsurf/mcp_config.json`) and **Claude Desktop** (`claude_desktop_config.json`):

```json
{ "mcpServers": { "linssi": { "command": "linssi", "args": ["mcp"] } } }
```

**VS Code** (`.vscode/mcp.json`):

```json
{ "servers": { "linssi": { "type": "stdio", "command": "linssi", "args": ["mcp"] } } }
```

Desktop apps don't always see your shell's `PATH`. If the server doesn't start, use the full path from `which linssi` as the command.

Server options go after `mcp` in the args:

| Option | Does |
|---|---|
| `--connect 9222` | captures through a browser you're signed in to (see [Signed-in pages](signed-in-pages.md)) |
| `--chrome PATH` | uses this browser binary instead of the one Linssi finds (also `$CHROME`) |

The server keeps one browser warm for its lifetime, runs up to 4 captures at once, and replaces the browser if it dies.

## Parameters

Every parameter is optional except `url`, which you can leave out only to carry on in a [session](#sessions).

### Page

| Parameter | Default | Does |
|---|---|---|
| `url` | | page to load. Bare `localhost` and loopback hosts use http, other bare hosts use https |
| `actions` | | [steps](#steps) to run after the page loads, before the shot |
| `session` | | keep the tab open under this name for later calls ([sessions](#sessions)) |
| `size` | `desktop` | viewport: `desktop` (1440×900 @2x), `iphone` (390×844 @3x), `ipad` (1024×1366 @2x), or `WxH`, `WxH@Nx` |
| `scale` | from `size` | device scale factor |
| `dark` | `false` | emulate `prefers-color-scheme: dark` |

### What to capture

| Parameter | Default | Does |
|---|---|---|
| `selector` | | capture the first element matching this CSS selector. Reaches into open shadow DOM |
| `padding` | `0` | CSS pixels around `selector` |
| `full_page` | `false` | the whole page height, in top-to-bottom tiles when tall. Can't be combined with `selector` |
| _(neither)_ | | the viewport, where the page is scrolled to |

### Waiting

Linssi always waits for the page to finish its own work before the shot: requests, short timers, spinners and skeletons, fonts, nearby images and entrance animations. These add to it:

| Parameter | Default | Does |
|---|---|---|
| `expect_text` | | wait for this text (case-insensitive), and fail if it never shows |
| `wait_for` | | wait until this CSS selector exists |
| `wait_ms` | `0` | extra delay after all other waiting |
| `timeout_seconds` | `30` | budget for the whole call, steps included |

### Look

| Parameter | Default | Does |
|---|---|---|
| `freeze_animations` | `false` | finish entrance animations, pause loops, video and the caret, for repeatable shots |
| `hide` | | CSS selectors to hide, such as cookie banners |
| `mask` | | CSS selectors to cover with gray, such as timestamps |

### Output

| Parameter | Default | Does |
|---|---|---|
| `format` | `png` | `png`, `jpg` or `webp` |
| `max_pixels` | `1150000` | pixels per image, about what Claude keeps before it downscales. Tall pages split into tiles rather than shrink. `0` turns the budget off |
| `output` | | also write the image to this path. Tiles are written as `NAME-1.png`, `NAME-2.png`, … |

### Signing in

| Parameter | Default | Does |
|---|---|---|
| `headers` | | extra request headers, such as `{"Authorization": "Bearer …"}`. Every request the page makes gets them, so use a scoped token |
| `storage_state` | | path to a [Playwright storage state](https://playwright.dev/docs/auth) or a cookie-array export |

## Steps

`actions` is a list of steps. They run in order after the page loads, and the page settles after each one, the same way it does before the shot. A step that navigates (a link, a form post) is followed to the new page.

```json
{"url": "localhost:3000/signup", "actions": [
  {"do": "type", "text": "Email", "value": "ada@example.com"},
  {"do": "type", "text": "Password", "value": "correct horse"},
  {"do": "select", "text": "Plan", "value": "Pro"},
  {"do": "click", "text": "Create account"},
  {"do": "wait", "text": "Welcome"}
]}
```

| `do` | Does | Needs |
|---|---|---|
| `click` | clicks the middle of the element with a real mouse event | a target |
| `type` | replaces the field's text with `value`. Without a target, types into the focused field | `value`, optional target |
| `press` | presses a key: `Enter`, `Escape`, `Tab`, `ArrowDown`, `PageDown`, `F5`, `Control+A`, `Shift+Tab`, `Meta+K` | `value`, optional target to focus first |
| `hover` | moves the mouse over the element | a target |
| `scroll` | scrolls the element into view, or scrolls by `y` pixels (negative is up) | a target, or `y` |
| `select` | picks a `<select>` option by its label or value | a target and `value` |
| `wait` | waits for text or a selector to show, or pauses `ms` milliseconds (at most 60000) | one of `text`, `selector`, `ms` |

**Targets.** Give a step either `text` or `selector`:

- `text` matches what you read on screen: an element's visible text, its label, `placeholder`, `aria-label`, `title` or `alt`. It's case-insensitive. An exact match wins over a partial one, and buttons and links win over plain text. For a field, a matching `<label>` targets its input.
- `selector` is a CSS selector, matched against visible elements, open shadow DOM included.

When several visible elements match, the first is used and the result warns how many matched, so you can narrow it down with a selector.

**Waiting for the target.** A step waits up to 5 s for its target to be visible, enabled and not covered by something else, scrolling it into view first. For slower content, add a `wait` step before it.

**Failures.** A failed step returns an error that names the step and the reason, together with a screenshot of the page as the step left it:

```
step 2 (click text "Billing"): text "Billing" is covered by <div.modal-backdrop>
```

Reasons include: no visible match, covered, disabled, read-only, not a text field, not a `<select>`, no such option, invalid selector, and text inside an iframe. A failure in the capture's own waiting after the steps (`expect_text`, `wait_for`, `selector`) starts with `after the steps:` instead.

**Typing is checked.** If a field rejects or reformats what was typed (a number field given letters, a mask, `maxlength`), the result warns with what the field shows.

**Built-in handling.** `alert`, `confirm` and "Leave site?" dialogs are accepted and listed in the warnings. Links, forms and `window.open` calls that would open a new tab load in the same tab, so the next step and the shot see them.

At most 50 steps per call.

## Sessions

To work step by step, give each call the same `session` name. The tab stays open between calls, and a call with no `url` carries on from the page the last call left:

```json
{"url": "localhost:3000", "session": "demo"}
{"session": "demo", "actions": [{"do": "click", "text": "New project"}]}
{"session": "demo", "actions": [{"do": "type", "text": "Name", "value": "Lighthouse"}], "selector": "form"}
```

Passing `url` in a session loads that page in the same tab, so it keeps its history and page state. Cookies are shared across all of the server's tabs.

Each call starts clean. Headers apply only to the call that passes them, and what one shot changes on the page for itself (`hide`, `mask`, `freeze_animations`, full-page layout) is undone before the next call.

Limits:

- At most 8 sessions stay open. Opening a ninth closes the least recently used idle one.
- A session closes after 15 minutes idle.
- A session whose page hangs in a script or crashes is closed, and the error says so. Pass `url` to start it again.
- Calls to the same session run one at a time.

## What comes back

A successful call returns the image (or one image per tile, top to bottom), then a short text summary:

```
Captured 480×312 CSS px @2x as png
Final URL: http://localhost:3000/billing, HTTP 200
Title: Billing
Warning: step 1: 2 visible elements match text "Billing"; used the first (<a.nav-link>)
```

The same information comes back as structured content:

```json
{"status": "ok", "url": "http://localhost:3000/billing", "mode": "element", "selector": "#plan",
 "css_width": 480, "css_height": 312, "scale": 2, "format": "png", "bytes": 48213, "tiles": 1,
 "final_url": "http://localhost:3000/billing", "http_status": 200, "title": "Billing",
 "warnings": [], "elapsed_ms": 412}
```

`files` lists the written paths when `output` was set and the page split into tiles. A failed call has `"status": "error"`, an `error` message, and `isError` set on the result.

**Warnings.** A capture is either right or it says why not. Warnings cover:

- HTTP 4xx and 5xx, and a navigation that failed (DNS error, refused connection)
- a redirect to what looks like a login page, or a sign-in screen shown in place: a password field, "Sign in with…" and "Continue with…" buttons, Apple and Google sign-in buttons
- an error page served with a success status ("Page not found" in the title or main heading)
- a bot check in place of the site (Cloudflare's "Just a moment…" and similar)
- a dialog or cookie wall covering the page (on a plain load, not after your own steps)
- a blank page, or an image that came out one flat color
- up to five console errors, and any dialogs the page opened
- a request that never finished (captured anyway after 5 s)
- the page still changing, data requests or a loading indicator still there, images still loading, or animations still running after the settle limits
- an endless feed on a full-page capture (scrolling stops after 5 s)
- several elements matching a step's target, or only a partial match
- downscaling below 0.75x (small text may be hard to read), and truncation past 8 tiles

## Recipes

**Check the app you're building.** Fail loudly unless the change actually shows:

```json
{"url": "localhost:3000/settings", "expect_text": "Notification preferences"}
```

**A README or docs screenshot.** Freeze motion, hide the cookie banner, cover what changes between runs, and write the file:

```json
{"url": "app.example.com", "freeze_animations": true, "hide": ["#cookie-banner"], "mask": [".timestamp"],
 "dark": true, "output": "docs/dashboard.png", "max_pixels": 0}
```

**A product demo, one frame per step.** Use a session, and write each frame:

```json
{"url": "localhost:3000", "session": "tour", "output": "demo/1-home.png"}
{"session": "tour", "actions": [{"do": "click", "text": "New invoice"}], "output": "demo/2-new.png"}
{"session": "tour", "actions": [{"do": "type", "text": "Customer", "value": "Acme"}, {"do": "press", "value": "Enter"}], "output": "demo/3-filled.png"}
{"session": "tour", "actions": [{"do": "click", "text": "Send"}, {"do": "wait", "text": "Sent"}], "output": "demo/4-sent.png"}
```

**Mobile.** `{"url": "example.com", "size": "iphone", "full_page": true}`

**One component.** `{"url": "localhost:6006/iframe.html?id=button--primary", "selector": "#storybook-root", "padding": 16}`
