# Limitations

Known gaps, and room to improve.

## Steps

- **Steps can't reach into iframes**, closed shadow roots, file pickers or native date pickers. Date inputs take a typed `value` instead. A step that can't find its target says when the page has iframes. Capture the frame's own URL instead.
- **Steps aren't a test runner.** There are no assertions beyond `wait` and `expect_text`, no drag and drop, and no multi-tab flows: new tabs load in the same tab.
- **Each step settles like a page load.** That's what keeps the shot right, but on a heavy site a step can take a second or two, where a raw automation tool would screenshot sooner and catch the page mid-change.
- **Cookies are shared** across the server's tabs and sessions, like tabs in one browser. A `storage_state` from one call stays signed in for later calls to that site.

## Signing in

- **Signing in takes a separate browser.** Chrome 136 and later won't let tools drive your everyday profile, so you sign in once more in Linssi's browser. Google sign-in may refuse a browser that is being remote-controlled; signing in with email, or exporting a session, works around it.
- **Saved sessions are cookies only.** Apps that keep their login in localStorage still need `--connect`.
- **A saved session belongs to a host, not a port.** Signing in to `localhost:3000` also applies to `localhost:8080`.
- **Some sites can't be signed in to at all.** Sites that block remote-controlled or headless browsers, or demand a CAPTCHA on each visit, stay locked. Linssi warns that it hit a sign-in screen or bot check instead of returning it as the page.

## Page checks

- **Sign-in detection is a heuristic.** A marketing page with a "Sign up with Google" button gets a false warning, and a sign-in screen built some other way can slip through.
- **Other checks are heuristics too.** Loading indicators are found by name (`spinner`, `skeleton`, `shimmer`, `loader` in a class, `aria-busy`, `role="progressbar"`). Error pages and bot checks are recognized by their title, heading or known markers. Content that arrives more than 5 s later with nothing pending is missed; use `expect_text` when you know what should be there.
- **Pages wider than the screen.** A full-page capture is as wide as the viewport. Content past the right edge is cut off without a warning; pick a wider `size` or capture the element.
- **Virtualized lists and infinite feeds.** Linssi captures the rows that rendered, crops the empty spacer and warns. A full-page capture scrolls once so lazy content loads, but doesn't keep loading an endless feed.

## Other

- **Speed depends on the site.** A local app captures in under a second; real sites with fonts, images and trackers take 1–4 s.
- **Platforms.** The install script covers macOS and Linux; Windows uses the release binary or `go install`. `linssi browser --install` has no Chrome for Testing build for Linux on ARM, so pass `--chrome` there.
- **No image diffs.** Linssi captures; comparing two captures is up to the agent.
