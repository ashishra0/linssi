<div align="center">

<img src="docs/assets/readme/logo.png" alt="A stippled lighthouse sending a beam of light across the sea" width="420">

# linssi

**Eyes and hands for your coding agent.**

Your agent opens a page in a real browser, clicks and types its way to the screen you want,<br />
and gets back a screenshot it can trust, or a clear reason why not.

[![GitHub stars](https://img.shields.io/github/stars/ashishra0/linssi?style=flat-square&logo=github)](https://github.com/ashishra0/linssi/stargazers)
[![Latest release](https://img.shields.io/github/v/release/ashishra0/linssi?style=flat-square)](https://github.com/ashishra0/linssi/releases)
[![Go reference](https://img.shields.io/badge/go-reference-00ADD8?style=flat-square&logo=go&logoColor=white)](https://pkg.go.dev/github.com/ashishra0/linssi)
[![MIT license](https://img.shields.io/badge/license-MIT-f4c430?style=flat-square)](LICENSE)

<a href="#get-started"><img alt="Get started" src="https://img.shields.io/badge/Get%20started-4493F8?style=for-the-badge" height="40"></a> <a href="docs/mcp.md"><img alt="MCP reference" src="https://img.shields.io/badge/MCP%20reference-111111?style=for-the-badge" height="40"></a> <a href="https://linssi.app"><img alt="linssi.app" src="https://img.shields.io/badge/linssi.app-F4B23C?style=for-the-badge" height="40"></a>

<br />

<img src="docs/assets/readme/hero.webp" alt="A billing page with an Upgrade dialog open: the Business plan is selected, 10 seats are chosen, ada@northwind.dev is typed into the billing email field, and the total due reads $96.00." width="1000" />

<sub>One call: click Upgrade, pick Business, choose 10 seats, type the email, capture. Taken by linssi.</sub>

</div>

## What linssi does

Agents build web apps they can't see. Linssi is an MCP server that gives them a camera: it loads the page in Chrome, waits until the page has really finished loading, and returns the screenshot sized for the model to read.

When the screen you want is behind a click, the agent says so in the same call: click this, type that, press Enter. Linssi waits for the page to settle after every step, so the shot shows the finished state, not a half-open modal.

And it doesn't lie. A sign-in wall, an error page served as success, a bot check, a blank render or a step that missed comes back with a warning or an error, not as a quiet "ok". On a benchmark of 50 pages built to fool screenshot tools, linssi reports none of its wrong images as fine.

Use it to let an agent check the app it's building, take screenshots for your README or docs, or walk through a product demo, without writing Playwright scripts.

## Get started

Install linssi:

```bash
curl -fsSL https://linssi.app/install | sh
```

Then add it to your agent:

```bash
claude mcp add linssi -- linssi mcp        # Claude Code
codex mcp add linssi -- linssi mcp         # Codex
```

With Node.js instead, no install step: `claude mcp add linssi -- npx -y linssi mcp`. For Cursor, Windsurf, Claude Desktop, VS Code and other MCP clients, see [Connect](docs/mcp.md#connect). Linssi needs a Chrome-family browser; if you don't have one, `linssi browser --install` downloads Chrome for Testing. It also installs with `go install github.com/ashishra0/linssi/cmd/linssi@latest`.

Then ask your agent something like:

> Open localhost:3000, go to Settings → Billing, and show me the upgrade dialog.

## Showcases

Each image was captured by linssi from the [demo app](site/demo/billing/index.html). [`scripts/readme-shots.sh`](scripts/readme-shots.sh) retakes them all.

### Fill in a form, then capture it

<img src="docs/assets/readme/steps.png" alt="The Upgrade your plan dialog alone, with Business selected, 10 seats and a billing email filled in." width="420" />

Steps target what's on screen, by visible text or label, and the dialog is captured on its own.

```json
{"url": "localhost:3000/demo/billing/", "selector": "dialog", "actions": [
  {"do": "click", "text": "Upgrade"},
  {"do": "click", "text": "Business"},
  {"do": "select", "text": "Seats", "value": "10"},
  {"do": "type", "text": "Billing email", "value": "ada@northwind.dev"}
]}
```

### One component, framed

<img src="docs/assets/readme/element.png" alt="The Team plan card alone: $48 a month, 1,440 of 2,000 builds used, with Upgrade and Manage seats buttons." width="640" />

```json
{"url": "localhost:3000/demo/billing/", "selector": "#plan", "padding": 24}
```

### A whole page

<img src="docs/assets/readme/full.webp" alt="The whole billing page from top to bottom: plan card, a year of invoices, and usage by project." width="640" />

Tall pages come back as top-to-bottom tiles at a size the model can still read, instead of one image shrunk past legibility.

```json
{"url": "localhost:3000/demo/billing/", "full_page": true}
```

### A sign-in wall, caught

The demo's settings page bounces signed-out visitors to its sign-in screen. Another tool would hand back the sign-in form as if it were the settings page. Linssi says what happened, in the same result as the image:

```
Captured 1440×900 CSS px @0.94x as png
Final URL: http://localhost:3000/demo/login/?next=/demo/settings/, HTTP 200
Title: Sign in · Northwind
Warning: redirected to what looks like a login page (http://localhost:3000/demo/login/?next=/demo/settings/); pass storage_state or headers, or connect to a logged-in browser
```

`linssi login app.example.com` signs in once, and later captures of that site use the session. See [signed-in pages](docs/signed-in-pages.md).

## How linssi works

1. **Your agent asks** for a page, and optionally the steps to get it into the right state.
2. **Linssi loads it** in a headless Chrome and waits for the page's own work to finish: requests, timers, spinners and skeletons, fonts, images and entrance animations.
3. **It runs the steps** one by one, waiting for the page again after each, and following any navigation a step starts.
4. **It takes the shot** and checks it: the HTTP status, where the page ended up, sign-in walls, error pages, bot checks, blank renders and console errors.
5. **Your agent gets** the image and a report with any warnings, so it can judge the shot without guessing.

To explore step by step, the agent keeps a tab open as a [session](docs/mcp.md#sessions) and carries on from where its last call left off.

## Also in the box

- **A command-line tool.** Everything the MCP tool does works from a shell, including steps: `linssi --click 'text=Upgrade' --selector dialog localhost:3000`. See [Command line](docs/cli.md).
- **Signed-in pages.** `linssi login` saves a session once, `--connect` captures through a browser you're signed in to, and `storage_state` takes a saved session file. See [Signed-in pages](docs/signed-in-pages.md).
- **A reliability benchmark.** `go run ./bench` counts the wrong images each tool reports as fine, for linssi, Iris and Playwright MCP, on the same browser. See [Contributing](CONTRIBUTING.md).

## Documentation

- [MCP reference](docs/mcp.md): connecting each client, every `capture` parameter, steps, sessions, what a call returns, and recipes.
- [Command line](docs/cli.md): the same captures and steps from a shell.
- [Signed-in pages](docs/signed-in-pages.md): `linssi login`, Linssi's own browser, session files and headers.
- [Limitations](docs/limitations.md): what linssi can't do yet, and where its checks are heuristics.
- [Changelog](CHANGELOG.md)

## Contributing

Found a page that captures wrong? [Open an issue](https://github.com/ashishra0/linssi/issues) with the URL or a small HTML page, and the `--json` report. Pull requests are welcome; see [CONTRIBUTING.md](CONTRIBUTING.md) for development setup and tests.

<a href="https://www.star-history.com/#ashishra0/linssi&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=ashishra0/linssi&type=Date&theme=dark" />
    <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=ashishra0/linssi&type=Date" />
    <img alt="linssi star history" src="https://api.star-history.com/svg?repos=ashishra0/linssi&type=Date" />
  </picture>
</a>

## License

[MIT](LICENSE)
