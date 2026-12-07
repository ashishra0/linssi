# linssi

A camera for agents. One command or MCP call returns one screenshot you can trust: the real page, logged in, fully rendered, and sized so the model can read it.

```
linssi example.com                          # 1440×900 @2x → example.com.png
linssi --full --dark tailwindcss.com        # full page, dark color scheme
linssi --selector '#hero' --padding 24 app.dev
linssi --connect 9222 localhost:3000/app    # through 'linssi browser', signed in
linssi --storage-state auth.json app.dev    # cookies + localStorage from a file
linssi -H 'Authorization: Bearer TOKEN' localhost:8080/admin
linssi --full --max-pixels 1150000 app.dev  # readable tiles sized for a model
linssi --freeze --hide '#cookie-banner' --mask '.timestamp' app.dev
linssi --click 'text=Settings' --click 'text=Billing' --selector '[role=dialog]' localhost:3000
cat urls.txt | linssi - -o shots/           # concurrent batch
```

## Install

```
curl -fsSL https://linssi.app/install | sh
# or
go install github.com/ashishra0/linssi/cmd/linssi@latest
```

Needs a Chrome-family browser (Chrome, Chromium, Edge or Brave), or Linssi's own: `linssi browser --install` downloads Chrome for Testing. Captures run headless with a throwaway profile, never your own.

## Give your agent eyes

```
claude mcp add linssi -- linssi mcp        # Claude Code
codex mcp add linssi -- linssi mcp         # Codex
```

Cursor and any other MCP client: command `linssi`, args `["mcp"]`. For Cursor, add this to `~/.cursor/mcp.json`:

```json
{ "mcpServers": { "linssi": { "command": "linssi", "args": ["mcp"] } } }
```

Add `"--connect", "9222"` to the args to capture signed-in pages (see below). If the installer said its folder isn't on your PATH, use the full path it printed as the command.

The server has one tool, `capture`. It loads a page, optionally clicks and types on it, and returns the image inline, or ordered tiles for tall pages, plus a report:

```json
{"status":"ok","url":"http://localhost:3000/billing","mode":"element","selector":"#plan","css_width":480,"css_height":312,"scale":2,"tiles":1,
 "final_url":"http://localhost:3000/billing","http_status":200,"title":"Billing","warnings":[],"elapsed_ms":412}
```

MCP captures default to 1.15 MP per image, about what Claude keeps before it downscales. Pass `max_pixels: 0` to turn the budget off.

## Clicking and typing

To get a page into the state you want to show (a modal open, a form filled in, a tab picked), give the capture steps. They run in order after the page loads, and the page settles after each one, the same way it does before the shutter: requests, spinners, animations and any navigation the step started.

```json
{"url": "localhost:3000", "actions": [
  {"do": "click", "text": "Settings"},
  {"do": "type", "text": "Email", "value": "ada@example.com"},
  {"do": "select", "text": "Plan", "value": "Pro"},
  {"do": "press", "value": "Enter"},
  {"do": "wait", "text": "Saved"}
], "selector": "[role=dialog]"}
```

| Step | Does | Needs |
|---|---|---|
| `click` | clicks the element's middle with a real mouse event | `text` or `selector` |
| `type` | replaces the field's text with `value`; with no target, types into whatever has focus | `value`, optional target |
| `press` | presses a key: `Enter`, `Escape`, `Tab`, `ArrowDown`, `Control+A`, `Shift+Tab`… | `value`, optional target to focus first |
| `hover` | moves the mouse over the element | `text` or `selector` |
| `scroll` | scrolls the element into view, or by `y` pixels | target or `y` |
| `select` | picks a `<select>` option by its label or value | target and `value` |
| `wait` | waits for `text` or `selector` to show, or `ms` milliseconds | one of them |

`text` matches what you'd read on screen: an element's visible text, its label, placeholder, `aria-label`, `title` or `alt`. An exact match wins over a partial one, and when several elements match, the first is used and the report says how many there were. A step waits up to 5 s for its target to be visible, enabled and not covered by something else; add a `wait` step for slower content.

When a step fails, the result is an error that names the step and says why (`step 2 (click text "Billing"): covered by <div.modal-backdrop>`), with a screenshot of the page as the step left it.

Steps also handle what would otherwise stall a page: `alert`, `confirm` and "Leave site?" dialogs are accepted and listed in the warnings, and links and `window.open` calls that would open a new tab load in the same one.

**Sessions.** To work step by step, pass the same `session` name on each call. The tab stays open, and a call with no `url` carries on from the page the last call left:

```json
{"url": "localhost:3000", "session": "demo"}
{"session": "demo", "actions": [{"do": "click", "text": "New project"}]}
{"session": "demo", "actions": [{"do": "type", "text": "Name", "value": "Lighthouse"}], "selector": "form"}
```

Up to 8 sessions stay open; past that, the least recently used one closes, and a session idle for 15 minutes closes on its own.

On the command line, `--click`, `--hover`, `--type`, `--press` and `--scroll` add steps in the order given. A target is a CSS selector, or `text=LABEL` to match visible text. `--step '{"do":"select","selector":"#plan","value":"Pro"}'` takes any step as JSON.

```
linssi --click '#email' --type 'ada@example.com' --press Enter --wait-for '.dashboard' localhost:3000/login
```

## Logged-in pages

The quickest way:

```
linssi login mymind.com      # opens Linssi's browser; sign in, and it saves the session
linssi mymind.com            # captures of mymind.com and its subdomains now use it
```

`linssi login` waits until the sign-in screen is gone, saves that site's cookies to Linssi's config folder, and closes the browser if it opened it. Captures use a saved session unless you pass `--storage-state`, `-H` or `--connect`. When the session expires, the capture says so and tells you to run `linssi login` again. It needs Linssi's browser, installed once with `linssi browser --install`.

Or set it up yourself:

1. **A browser you sign in to once.** Linssi has its own browser: [Chrome for Testing](https://developer.chrome.com/blog/chrome-for-testing), with its own name, icon and profile, so it never gets mixed up with the browser you use every day.

   ```
   linssi browser --install    # first time: downloads Chrome for Testing (~150 MB) and opens it
   linssi browser              # later: opens it, or a new window if you closed the last one
   ```

   Sign in to your apps in that window; the profile keeps the logins. Then capture through it:

   ```
   linssi --connect 9222 localhost:3000/app
   claude mcp add linssi -- linssi mcp --connect 9222
   ```

   Linssi opens its own tab, captures, and closes that tab only; the browser keeps running. `linssi browser --status` shows whether it's running, and `linssi browser --stop` quits it. Both act only on the browser `linssi browser` started, never on another browser on the same port.

   Why a separate browser: Chrome 136 and later refuse remote debugging on your everyday profile, so `--connect` can't reach the Chrome you browse with. Linssi doesn't open a second copy of your everyday browser on its own, because that copy looks just like yours. To use one anyway, pass `--chrome PATH`.
2. **Saved session.** `--storage-state auth.json` takes a [Playwright storage state](https://playwright.dev/docs/auth) or a cookie-array export from a browser extension. To make one without an extension, sign in through `linssi browser`, then save its cookies:

   ```
   linssi session export --domain mymind.com -o mymind.json
   linssi --storage-state mymind.json access.mymind.com     # headless, no browser window needed
   ```

   The file holds your logins: keep it private and out of git. It saves cookies only, so a site that keeps its login in localStorage still needs `--connect`.
3. **Headers.** `-H 'Name: value'`, repeatable. Every request the page makes gets them, third-party ones too, so use a scoped token.

## Warnings

Before the shutter fires, Linssi waits for the page to finish its own work: short timers set while it starts, fetch and XHR requests, spinners and skeletons on screen, fonts, nearby images and entrance animations, each with a cap. `--expect-text TEXT` (MCP: `expect_text`) goes further: the capture waits for that text and fails if it never shows.

The JSON report (`--json`) and every MCP result carry the final URL, HTTP status and title. The normal CLI output prints the warnings, and the final URL when the page redirected. Warnings cover:

- HTTP 4xx and 5xx
- a redirect to what looks like a login page
- a sign-in or sign-up screen shown in place, with no redirect: a password field, a "Sign in with…" or "Continue with…" button, or the Apple or Google sign-in button on the first screen
- an error page served with a success status ("Page not found" in the title or main heading)
- a bot check in place of the site (Cloudflare's "Just a moment…" and similar)
- a dialog or cookie wall covering the page
- a blank page, or an image that came out one flat color
- up to five console errors
- a request that never finished (captured anyway after 5 s)
- the page still changing, data requests or a loading indicator (spinner, skeleton) still there, images still loading, or animations still running after the settle limits
- an endless feed on a full-page capture (scrolling stops after 5 s)
- downscaling below 0.75x (small text may be hard to read)
- truncation past 8 tiles

## Develop

```
go test ./...          # browser tests use the Chrome found on this machine
go build ./cmd/linssi
go run ./bench         # reliability benchmark: silent failures per tool
```

`bench/cases.json` is a corpus of pages that break screenshot tools (late content, skeletons, sign-in walls, error pages served as 200, bot challenges, very tall pages), served from local fixtures in `bench/fixtures.go`. Each capture is graded from its pixels and its report: right, flagged, or a silent failure (a wrong image reported as ok). `-tools linssi,iris,playwright` picks the tools (Playwright MCP runs pinned through `npx`), every tool gets the same browser (`-chrome`, default `$CHROME` or the one Linssi finds), `-live` adds a few real sites, `-only REGEXP` narrows the cases. It runs nightly in CI.

Releases: push a `v*` tag; `.github/workflows/release.yml` builds macOS, Linux and Windows binaries, which `site/install.sh` (served at linssi.app/install) downloads.

Website: `site/` is a static site, deployed to Cloudflare at linssi.app with `npx wrangler deploy`. `go run scripts/art.go` redraws the hero art, and `sh scripts/shots.sh` retakes every screenshot on the page with Linssi itself.

## Limitations

Known gaps, and room to improve:

- **Steps can't reach into iframes**, closed shadow roots, file pickers or native date pickers (date inputs take a typed `value` instead). A step that can't find its target inside an iframe says so; capture the frame's own URL.
- **Steps aren't a test runner.** There are no assertions beyond `wait` and `expect_text`, no drag and drop, and no multi-tab flows: new tabs load in the same tab.
- **Each step settles like a page load.** That's what keeps the shot right, but on a heavy site a step can take a second or two, where a raw automation tool would screenshot sooner and catch the page mid-change.

- **Signing in takes a separate browser.** Chrome 136 and later won't let tools drive your everyday profile, so you sign in once more in Linssi's browser. Google sign-in may refuse a browser that is being remote-controlled; signing in with email, or exporting a session, works around it.
- **Saved sessions are cookies only.** `linssi login` and `linssi session export` save cookies; apps that keep their login in localStorage still need `--connect`.
- **A saved session belongs to a host, not a port.** Signing in to `localhost:3000` also applies to captures of `localhost:8080`.
- **Some sites can't be signed in to at all.** Sites that block remote-controlled or headless browsers, or demand a CAPTCHA or device check on each visit, stay locked. Linssi warns that it hit a sign-in screen or bot check instead of returning it as the page.
- **Sign-in detection is a heuristic.** It catches login redirects, password fields, "Sign in with…" or "Continue with…" buttons, and the Apple and Google sign-in buttons. A marketing page with a "Sign up with Google" button gets a false warning, and a sign-in screen built some other way can slip through.
- **Other page checks are heuristics too.** Loading indicators are found by name (`spinner`, `skeleton`, `shimmer`, `loader` in a class, `aria-busy`, `role="progressbar"`); one named some other way isn't waited for. Error pages and bot checks are recognized by their title, heading or known markers. Content that arrives later than 5 s with no request or indicator pending is missed; use `--expect-text` when you know what should be there.
- **Pages wider than the screen.** A full-page capture is as wide as the viewport, like the browser window. Content past the right edge (a wide table, a horizontal layout) is cut off without a warning; pick a wider `--size` or capture the element.
- **Virtualized lists.** A list that renders only the rows on screen has nothing below them to capture. Linssi captures the rendered rows, crops the empty spacer and warns.
- **Infinite feeds.** A full-page capture scrolls once so lazy content loads, but it doesn't keep loading an endless feed. You get what has loaded.
- **Speed depends on the site.** A local app captures in under a second. Real sites with fonts, images and trackers take 1–4 s.
- **Platforms.** The install script covers macOS and Linux; Windows uses the release binary or `go install`. `linssi browser --install` has no Chrome for Testing build for Linux on ARM, so pass `--chrome` there.
- **No image diffs.** Linssi captures; comparing two captures is up to the agent.
