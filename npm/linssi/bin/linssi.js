#!/usr/bin/env node
// Runs the linssi binary for this computer. npm installs only the matching
// platform package (linssi-darwin-arm64 and so on) from optionalDependencies.
"use strict";
const { spawnSync } = require("child_process");

const pkg = `linssi-${process.platform}-${process.arch}`;
const exe = process.platform === "win32" ? "linssi.exe" : "linssi";
let bin;
try {
  bin = require.resolve(`${pkg}/bin/${exe}`);
} catch {
  console.error(
    `linssi: no prebuilt binary for ${process.platform}-${process.arch} (${pkg} isn't installed).\n` +
      "Install it with: go install github.com/ashishra0/linssi/cmd/linssi@latest"
  );
  process.exit(1);
}

// stdio is inherited, so `linssi mcp` speaks MCP over this process's stdin and stdout.
const r = spawnSync(bin, process.argv.slice(2), { stdio: "inherit", windowsHide: true });
if (r.error) {
  console.error(`linssi: ${r.error.message}`);
  process.exit(1);
}
if (r.signal) process.kill(process.pid, r.signal);
process.exit(r.status ?? 1);
