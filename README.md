# linssi

Eyes and hands for agents. An MCP server that opens a page in a real browser, clicks and types its way to the state you want, and returns a screenshot you can trust: the real page, fully rendered, sized for the model to read, and flagged when something is wrong.

Use it to let an agent check the app it's building, take screenshots for a README or docs, or walk through a product demo, without writing Playwright scripts.

```json
{"url": "localhost:3000", "actions": [{"do": "click", "text": "Settings"}, {"do": "click", "text": "Billing"}], "selector": "[role=dialog]"}
```

That one call loads the app, opens Settings, picks Billing, waits for the page to settle after each step, and returns the dialog as an image.

- [Install](#install)
- [Connect your agent](#connect-your-agent)
- [The capture tool](#the-capture-tool)
- [Steps](#steps)
- [Sessions](#sessions)
- [What comes back](#what-comes-back)
- [Recipes](#recipes)
- [Signed-in pages](#signed-in-pages)
- [Command line](#command-line)
- [Limitations](#limitations)
- [Develop](#develop)

## Install

```
curl -fsSL https://linssi.app/install | sh
# or
go install github.com/ashishra0/linssi/cmd/linssi@latest
```

Linssi needs a Chrome-family browser (Chrome, Chromium, Edge or Brave). If you don't have one, `linssi browser --install` downloads Chrome for Testing. Captures run headless with a throwaway profile, never your own.

## Connect your agent

The server is `linssi mcp`, over stdio.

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
| `--connect 9222` | captures through a browser you're signed in to (see [Signed-in pages](#signed-in-pages)) |
| `--chrome PATH` | uses this browser binary instead of the one Linssi finds (also `$CHROME`) |

The server keeps one browser warm for its lifetime, runs up to 4 captures at once, and replaces the browser if it dies.

## The capture tool

The server has one tool, `capture`. Every parameter is optional except `url`, which you can leave out only to carry on in a [session](#sessions).

**Page**

| Parameter | Default | Does |
|---|---|---|
| `url` | | page to load. Bare `localhost` and loopback hosts use http, other bare hosts use https |
| `actions` | | [steps](#steps) to run after the page loads, before the shot |
| `session` | | keep the tab open under this name for later calls ([sessions](#sessions)) |
| `size` | `desktop` | viewport: `desktop` (1440×900 @2x), `iphone` (390×844 @3x), `ipad` (1024×1366 @2x), or `WxH`, `WxH@Nx` |
| `scale` | from `size` | device scale factor |
| `dark` | `false` | emulate `prefers-color-scheme: dark` |

**What to capture**

| Parameter | Default | Does |
|---|---|---|
| `selector` | | capture the first element matching this CSS selector. Reaches into open shadow DOM |
| `padding` | `0` | CSS pixels around `selector` |
| `full_page` | `false` | the whole page height, in top-to-bottom tiles when tall. Can't be combined with `selector` |
| _(neither)_ | | the viewport, where the page is scrolled to |

**Waiting**

Linssi always waits for the page to finish its own work before the shot: requests, short timers, spinners and skeletons, fonts, nearby images and entrance animations. These add to it:

| Parameter | Default | Does |
|---|---|---|
| `expect_text` | | wait for this text (case-insensitive), and fail if it never shows |
| `wait_for` | | wait until this CSS selector exists |
| `wait_ms` | `0` | extra delay after all other waiting |
| `timeout_seconds` | `30` | budget for the whole call, steps included |

**Look**

| Parameter | Default | Does |
|---|---|---|
| `freeze_animations` | `false` | finish entrance animations, pause loops, video and the caret, for repeatable shots |
| `hide` | | CSS selectors to hide, such as cookie banners |
| `mask` | | CSS selectors to cover with gray, such as timestamps |

**Output**

| Parameter | Default | Does |
|---|---|---|
| `format` | `png` | `png`, `jpg` or `webp` |
| `max_pixels` | `1150000` | pixels per image, about what Claude keeps before it downscales. Tall pages split into tiles rather than shrink. `0` turns the budget off |
| `output` | | also write the image to this path. Tiles are written as `NAME-1.png`, `NAME-2.png`, … |

**Signing in**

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

## Signed-in pages

The quickest way is to sign in once:

```
linssi login mymind.com      # opens Linssi's browser; sign in, and it saves the session
```

From then on, captures of that site and its subdomains, from the command line or the MCP server, use the saved session. When it expires, the capture says so and tells you to run `linssi login` again. `linssi login` needs Linssi's browser, installed once with `linssi browser --install`.

Or set it up yourself:

1. **A browser you sign in to once.** Linssi has its own browser: [Chrome for Testing](https://developer.chrome.com/blog/chrome-for-testing), with its own name, icon and profile, so it's never mixed up with your everyday browser.

   ```
   linssi browser --install    # first time: downloads Chrome for Testing (~150 MB) and opens it
   linssi browser              # later: opens it, or a new window if you closed the last one
   ```

   Sign in to your apps in that window, then start the server through it:

   ```
   claude mcp add linssi -- linssi mcp --connect 9222
   ```

   Linssi opens its own tabs in that browser and closes only those. `linssi browser --status` shows whether it's running, and `linssi browser --stop` quits it.

   Why a separate browser: Chrome 136 and later refuse remote debugging on your everyday profile. To use another browser anyway, pass `--chrome PATH`.

2. **A saved session file.** Pass `storage_state` (CLI: `--storage-state`). To make one, sign in through `linssi browser`, then:

   ```
   linssi session export --domain mymind.com -o mymind.json
   ```

   The file holds your logins: keep it private and out of git. It saves cookies only, so a site that keeps its login in localStorage still needs `--connect`.

3. **Headers.** Pass `headers` (CLI: `-H 'Name: value'`, repeatable).

## Command line

Everything the tool does works from a shell too:

```
linssi example.com                          # 1440×900 @2x → example.com.png
linssi --full --dark tailwindcss.com        # full page, dark color scheme
linssi --selector '#hero' --padding 24 app.dev
linssi --size iphone -o mobile.webp app.dev
linssi --freeze --hide '#cookie-banner' --mask '.timestamp' app.dev
linssi --expect-text 'Dashboard' --json localhost:3000
cat urls.txt | linssi - -o shots/           # concurrent batch
```

Steps are flags, run in the order given. A target is a CSS selector, or `text=LABEL` to match visible text:

```
linssi --click 'text=Settings' --click 'text=Billing' --selector '[role=dialog]' localhost:3000
linssi --click '#email' --type 'ada@example.com' --press Enter --wait-for '.dashboard' localhost:3000/login
linssi --scroll 'text=Pricing' --hover 'text=Pro' app.dev
linssi --step '{"do":"select","selector":"#plan","value":"Pro"}' app.dev
```

`--type` types into the focused field, so click the field first. `--scroll` takes pixels or a target, and `--step` takes any step as JSON. Run `linssi -h` for every flag. `--json` prints the same report the MCP tool returns.

## Limitations

**Steps**

- **Steps can't reach into iframes**, closed shadow roots, file pickers or native date pickers. Date inputs take a typed `value` instead. A step that can't find its target says when the page has iframes. Capture the frame's own URL instead.
- **Steps aren't a test runner.** There are no assertions beyond `wait` and `expect_text`, no drag and drop, and no multi-tab flows: new tabs load in the same tab.
- **Each step settles like a page load.** That's what keeps the shot right, but on a heavy site a step can take a second or two, where a raw automation tool would screenshot sooner and catch the page mid-change.
- **Cookies are shared** across the server's tabs and sessions, like tabs in one browser. A `storage_state` from one call stays signed in for later calls to that site.

**Signing in**

- **Signing in takes a separate browser.** Chrome 136 and later won't let tools drive your everyday profile, so you sign in once more in Linssi's browser. Google sign-in may refuse a browser that is being remote-controlled; signing in with email, or exporting a session, works around it.
- **Saved sessions are cookies only.** Apps that keep their login in localStorage still need `--connect`.
- **A saved session belongs to a host, not a port.** Signing in to `localhost:3000` also applies to `localhost:8080`.
- **Some sites can't be signed in to at all.** Sites that block remote-controlled or headless browsers, or demand a CAPTCHA on each visit, stay locked. Linssi warns that it hit a sign-in screen or bot check instead of returning it as the page.

**Page checks**

- **Sign-in detection is a heuristic.** A marketing page with a "Sign up with Google" button gets a false warning, and a sign-in screen built some other way can slip through.
- **Other checks are heuristics too.** Loading indicators are found by name (`spinner`, `skeleton`, `shimmer`, `loader` in a class, `aria-busy`, `role="progressbar"`). Error pages and bot checks are recognized by their title, heading or known markers. Content that arrives more than 5 s later with nothing pending is missed; use `expect_text` when you know what should be there.
- **Pages wider than the screen.** A full-page capture is as wide as the viewport. Content past the right edge is cut off without a warning; pick a wider `size` or capture the element.
- **Virtualized lists and infinite feeds.** Linssi captures the rows that rendered, crops the empty spacer and warns. A full-page capture scrolls once so lazy content loads, but doesn't keep loading an endless feed.

**Other**

- **Speed depends on the site.** A local app captures in under a second; real sites with fonts, images and trackers take 1–4 s.
- **Platforms.** The install script covers macOS and Linux; Windows uses the release binary or `go install`. `linssi browser --install` has no Chrome for Testing build for Linux on ARM, so pass `--chrome` there.
- **No image diffs.** Linssi captures; comparing two captures is up to the agent.

## Develop

```
go test ./...          # browser tests use the Chrome found on this machine
go build ./cmd/linssi
go run ./bench         # reliability benchmark: silent failures per tool
```

The tests include `chaos_test.go`, hostile pages that must end with a result or a clear error, never hang, and leave no tab behind. `bench/cases.json` is a corpus of pages that break screenshot tools, served from local fixtures in `bench/fixtures.go`. Each capture is graded from its pixels and its report: right, flagged, or a silent failure (a wrong image reported as ok). `-tools linssi,iris,playwright` picks the tools, `-live` adds a few real sites, and `-only REGEXP` narrows the cases. It runs nightly in CI.

Releases: push a `v*` tag; `.github/workflows/release.yml` builds macOS, Linux and Windows binaries, which `site/install.sh` (served at linssi.app/install) downloads.

Website: `site/` is a static site, deployed to Cloudflare at linssi.app with `npx wrangler deploy`. `go run scripts/art.go` redraws the hero art, and `sh scripts/shots.sh` retakes every screenshot on the page with Linssi itself.

## License

MIT
