# Changelog

## Unreleased

Linssi can now get a page into the state worth capturing, without Playwright.

### Added
- Steps: `actions` on the MCP `capture` tool (and `--click`, `--hover`, `--type`, `--press`, `--scroll`, `--step` on the command line) click, type, press keys, hover, scroll, pick `<select>` options and wait, before the shot. Targets are visible text or CSS selectors. The page settles after every step, and navigations a step starts are followed.
- Sessions: `session` keeps a tab open across MCP calls, so an agent can work step by step; a call without `url` carries on where the last one left off.
- A failed step returns an error naming the step and why (not found, covered, disabled, not a field), with a screenshot of where it stopped.
- `alert`, `confirm` and "Leave site?" dialogs are accepted and listed in the warnings, instead of freezing the page until the timeout.
- Sessions start each call clean: headers from an earlier call aren't sent again, and what a shot changed for itself (hide, mask, freeze, full-page layout) is undone. A session whose page hangs or crashes closes and says so.
- Typing checks its work: a read-only field or no focused field is an error, and a field that rejects or reformats the text is noted.
- Warning when a navigation fails (DNS error, refused connection), instead of returning the browser's error page as the site.
- linssi is on npm: `npx -y linssi mcp` runs the MCP server with no separate install, on macOS, Linux and Windows.
- A Claude plugin in `plugin/` bundles the MCP server with a skill that tells Claude when and how to capture.

### Fixed
- A `data:` URL that Chrome never reports finished (a date input's icon, for one) no longer holds every capture of that page for 2 s.
- A page that replaces `requestAnimationFrame` or `setTimeout`, or a tab in the background, no longer stalls settling until the timeout.
- Closing a camera twice no longer panics.
- Element captures of something hidden (inside a closed `<details>`, say) fail with a reason, instead of capturing an unrelated strip of the page.
- A step targeting a label by its text ("Seats") finds the field it labels, not a button that mentions the same word ("Manage seats").


## v0.3.0

A capture is either right or says why not. On the benchmark's 50 local pages, Linssi returns no wrong image reported as fine.

### Added
- `linssi login SITE`: sign in once in Linssi's browser, and captures of that site and its subdomains use the saved session. An expired session says to run `linssi login` again.
- `linssi browser --install` downloads Chrome for Testing as Linssi's own browser, with its own name, icon and profile, so it's never confused with your everyday browser. `--status` and `--stop` touch only that browser.
- `linssi session export` saves the browser's cookies as a storage-state file for `--storage-state`.
- `--expect-text` / `expect_text`: fail the capture unless that text appears.
- A reliability benchmark (`go run ./bench`) that counts silent failures for Linssi, Iris and Playwright MCP on the same browser.

### Long pages and elements
- Full-page captures work when the page scrolls inside an element (app shells, Webflow) or `body` is the scroller, instead of coming back one screen tall.
- A bar fixed to the bottom of the screen (cookie banner, chat button, tab bar) shows at the bottom of a full-page capture, not over the middle of the page.
- A virtualized list is cropped to its rendered rows with a warning, instead of tens of thousands of pixels of white.
- A tall element splits into readable tiles like a full page, instead of shrinking into one unreadable image.
- Selectors reach into open shadow DOM.

### New warnings
- Sign-in screens served without a redirect: password fields, "Sign in with…" / "Continue with…" buttons, Apple and Google sign-in buttons.
- Error pages served with HTTP 200, bot checks, dialogs or cookie walls over the page, images of one flat color, data requests or loading indicators still pending, endless feeds.

### Changed
- Settling waits for the page's own work (short timers, fetch and XHR, visible loading indicators) for up to 5 s, instead of fixed delays.

See the README's Limitations for what's still out of reach.
