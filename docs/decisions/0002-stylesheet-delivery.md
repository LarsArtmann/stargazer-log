# ADR 0002: The shell's stylesheet is a compiled Tailwind artifact served at `/app.css`

- Status: accepted 2027-01-02
- Scope: the browser UI in `views/`

## Context

The appshell frame emits `<link rel="stylesheet" href="/app.css">` because
`layout.DefaultPageProps` sets `CSSPath` to `/app.css`, and the shell's
markup (and every templ-components component it renders) is styled with
Tailwind utility classes. Appshell itself delivers no CSS. The service
registered no route for `/app.css`, so the request fell through to the HTML
error response and the browser refused it as `text/html`, leaving the
dashboard unstyled.

templ-components ADR-0050 defines two delivery layouts for the consumer's
Tailwind build: the vendored layout (the entry scans `vendor/` after
`go mod vendor`) and the synced layout (stamped copies of the class corpora
and library CSS beside the entry, refreshed by `tc css sync`). This repo's
`vendor/` is gitignored and not present where CI compiles or builds, so the
vendored layout would point at a tree that does not exist there.

## Decision

- The Tailwind v4 entry is `css/app.css` in the **synced layout**: it scans
  `views/**/*.templ` and `views/**/*.go` plus the stamped
  `templ-components-classes.txt` and `appshell-classes.txt` inventories, and
  imports `templ-components.css`.
- The library-owned copies are produced by
  `GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css sync`
  and committed. templ-components is pinned at v1.30.1, the release whose
  `tc css sync` also writes appshell's class inventory.
- The compiled, minified artifact is committed at `views/static/app.css` so
  `go build` needs no Tailwind toolchain. It is embedded in the binary and
  served at `GET /app.css` (`views/stylesheet.go`) with `Cache-Control:
  no-cache` and an ETag over the bytes; `http.ServeContent` answers
  revalidation with 304.
- Four gates keep it honest: `tc css check` / `tc doctor` in CI and the dev
  loop, the flake's `css-drift` check (rebuilds in the sandbox and compares
  byte for byte), the views render test (`TestMount_ServesTheCompiledStylesheet`),
  and the endpoint probes (`scripts/probe.sh`, `image-smoke.sh`,
  `systemd-smoke.sh`).

## Alternatives

- **Drop the link (`CSSPath: ""`).** Rejected: the page is built from
  Tailwind-classed components; removing the link hides the bug instead of
  styling the page.
- **Vendored layout.** Rejected: `vendor/` is gitignored and absent in CI /
  sandbox builds; an entry pointing into it fails `tc css check` on a clean
  checkout.
- **Tailwind Play CDN.** Rejected: a third-party runtime dependency, a
  CSP-hostile inline script, and wrong for a self-hosted production service.

## Reopen conditions

- If `go mod vendor` becomes a committed or build-time step everywhere the
  CSS is compiled, the vendored layout removes the 1.2 MB of synced class
  corpora from the repo.
- If a content-hashed stylesheet URL is introduced, the `no-cache`
  revalidation can become `immutable` and the ETag can be replaced by the
  hash in the filename.
