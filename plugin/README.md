# Linssi for Claude

Linssi gives Claude eyes and hands in a browser. Claude opens a page in headless Chrome, clicks, types and scrolls its way to the screen you asked about, and gets back a screenshot with a report: the final URL, the HTTP status, and warnings when the page is a sign-in wall, an error page, a bot check or a blank render. Use it to check the app you're building, or to take screenshots for a README, docs or a demo.

This plugin adds the linssi MCP server (its `capture` tool) and a skill that tells Claude when and how to use it.

## Requirements

- Node.js 18 or later, for `npx`. The server is the [`linssi`](https://www.npmjs.com/package/linssi) npm package, pinned to the version in `.mcp.json`; it installs a prebuilt binary for macOS, Linux or Windows.
- A Chrome-family browser. Without one, run `npx linssi browser --install` to download Chrome for Testing.

## Try it

> Open localhost:3000, click Settings, and show me the billing page.

## Privacy and data

Linssi runs entirely on your computer. It has no telemetry, no account and no server of its own.

- It loads only the pages Claude asks for, in a local headless Chrome. Those pages' own servers see the visit, as with any browser.
- The screenshots and reports go back to Claude in your session. Files are written only where a call's `output` parameter says.
- Cookies or headers you pass (`storage_state`, `headers`, `linssi login`) are sent only to the sites they belong to, and saved sessions stay in your linssi config folder.

## More

Full tool reference, command line and limitations: https://github.com/ashishra0/linssi. MIT licensed.
