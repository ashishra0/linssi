---
name: linssi
description: Look at a web page or the app being built, click and type to reach a screen, and take screenshots for checks, READMEs, docs or demos. Use when asked to see, check, screenshot or show a page, or to verify a UI change in the browser.
---

Use the `capture` tool from the linssi MCP server.

- Pass `url` (a local dev server like `localhost:3000` works). Check the text result before trusting the image: a `Warning:` line means the shot may not show what was asked for (a sign-in page, an error page, a blank render). Report it instead of describing the image as correct.
- To reach a state behind interaction, pass `actions` in order: `{"do": "click", "text": "Upgrade"}`, `{"do": "type", "text": "Email", "value": "ada@example.com"}`, `{"do": "select", ...}`, `{"do": "press", "value": "Enter"}`, `{"do": "scroll", ...}`, `{"do": "hover", ...}`, `{"do": "wait", "ms": 500}`. Target by visible text or label first; use `selector` only when text is ambiguous.
- To capture one component, pass `selector` (with `padding`); for the whole page, `full_page: true`; for a phone, `size: "iphone"`.
- To explore step by step, pass the same `session` name on each call and leave `url` out to carry on from the current page.
- For README or docs images, use `freeze_animations: true` to stop carets and animations, and save with `output`.
- Signed-in pages need `storage_state` or `headers`; the user can run `linssi login <site>` once.

Full reference: https://github.com/ashishra0/linssi/blob/main/docs/mcp.md
