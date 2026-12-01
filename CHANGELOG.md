# Changelog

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
