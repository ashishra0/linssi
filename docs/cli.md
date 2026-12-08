# Command line

Everything the MCP tool does works from a shell too. Flags match the [MCP parameters](mcp.md#parameters).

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
