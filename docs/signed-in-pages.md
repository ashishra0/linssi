# Signed-in pages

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
