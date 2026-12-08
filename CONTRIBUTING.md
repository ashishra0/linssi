# Contributing

Bug reports and pull requests are welcome. If a page captures wrong, open an issue with the URL (or a minimal HTML page) and the `--json` report.

## Develop

```
go test ./...          # browser tests use the Chrome found on this machine
go build ./cmd/linssi
go run ./bench         # reliability benchmark: silent failures per tool
```

The tests include `chaos_test.go`, hostile pages that must end with a result or a clear error, never hang, and leave no tab behind. `bench/cases.json` is a corpus of pages that break screenshot tools, served from local fixtures in `bench/fixtures.go`. Each capture is graded from its pixels and its report: right, flagged, or a silent failure (a wrong image reported as ok). `-tools linssi,iris,playwright` picks the tools, `-live` adds a few real sites, and `-only REGEXP` narrows the cases. It runs nightly in CI.

Releases: push a `v*` tag; `.github/workflows/release.yml` builds macOS, Linux and Windows binaries, which `site/install.sh` (served at linssi.app/install) downloads.

Website: `site/` is a static site, deployed to Cloudflare at linssi.app with `npx wrangler deploy`. `go run scripts/art.go` redraws the hero art, and `sh scripts/shots.sh` retakes every screenshot on the page with Linssi itself.
