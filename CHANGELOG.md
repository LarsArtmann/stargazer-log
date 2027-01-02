# Changelog

All notable changes to this project are documented in this file.

## [Unreleased]

### Added

- The shell's stylesheet is served: `GET /app.css` answers the compiled
  Tailwind v4 artifact (embedded, ETag + `no-cache`) instead of falling
  through to the HTML 404 body that the browser refused as `text/html`.
  The synced entry and `tc css sync` library inputs live in `css/`, the
  artifact in `views/static/app.css`; templ-components moved v1.28.0 →
  v1.30.1 so the sync carries appshell's class inventory. Gated by
  `tc css check`, `tc doctor`, the flake's `css-drift` check, and the
  endpoint probes.
- A system service on evo-x2 (SystemNix, `modules/nixos/services/stargazer-log.nix`):
  `stargazer-log serve` on loopback behind the host's reverse proxy at
  `stargazer-log.home.lan`, `Type=notify` with `WatchdogSec=30s`, a dynamic
  user, the token as a systemd credential (`GITHUB_TOKEN` is exported by a
  launcher in front of the binary, and a placeholder exports nothing), two
  health checks (liveness on `/healthz`, the census on `/api/stars`) and a
  dashboard tile. Proven there by a VM test that starts the real unit under
  its sandbox: READY=1, the watchdog stamp, the token reaching the process
  after a restart, a clean stop. Live on the host since 2026-12-31. The
  census check is `knownRed` there until the token is set: it fails on
  purpose (an anonymous sweep answers 401), so it pages nobody.

### Resolved outside this repository

- T-4 (a systemd user unit) and T-16 (a LAN firewall rule on the dev host):
  the system service behind the host's proxy supersedes both. No port is
  opened; the proxy is the LAN's door.

## [0.1.0] — 2026-12-29

First working release: the fleet-wide star dashboard.

### Added

- The census: a bounded-concurrent GitHub sweep of one owner's public
  repositories (forks dropped) and their stargazers with star timestamps,
  served behind a TTL with a refresh budget (`internal/stars`).
- The dashboard: stat tiles, the newest 100 star events, the per-repository
  rollup, the sweep-again affordance, the token hint, and the
  sweep-failure-with-last-good-census contract (`views/`).
- The JSON surface: `GET /api/stars` (ETag-cached) and
  `POST /api/sweeps` (`internal/api`).
- The dependency decision record (`STACK.md`), the domain vocabulary
  (`docs/DOMAIN_LANGUAGE.md`), and the app's agent notes (`AGENTS.md`).

### Scaffolded

- From [go-service-template](https://github.com/LarsArtmann/go-service-template)
  (go-appkit preset spine v0.2.0, cmdguard v5.1.0, templ v0.3.1118):
  module path, names, brand, and nix outputs renamed end to end; the
  archetype's rename proofs (zero old-path matches, race suite, flake
  check) all green under the new identity.
- Foundation decisions recorded per the stack-selection skill: go-appkit
  preset (fleet default), appshell + templ-components, go-github-kit v0.3.3
  over google/go-github/v69, deliberately-excluded rows for CQRS,
  persistence, and charting.
- The template-era docs corpus (status reports, drafts, planning scratch)
  was removed with the scaffold: it is the archetype repo's own history,
  and a renamed adopter starts a clean corpus (docs-gates freshness,
  cadence, and annotate all green over the clean corpus).
- The repo is published as
  [github.com/LarsArtmann/stargazer-log](https://github.com/LarsArtmann/stargazer-log)
  (public, topics: go, github, stars, dashboard, http).
- The operator contract is documented honestly: the listen address is
  `APP_ADDR` (there is no `PORT` key; the `:8080` default collides with
  signoz on the dev host), and LAN access is a host-firewall question
  (nixos-fw allowlist) — README quick start and AGENTS gotchas carry the
  recipes.

### Fixed

- CI is green end to end on
  [github.com/LarsArtmann/stargazer-log](https://github.com/LarsArtmann/stargazer-log)
  (build/vet/test, the events-tagged build, lint at the fleet's
  golangci v2.16.0, the templ regen drift check, the OCI image build):
  the first three runs were red over a stale lint pin, 33 real findings,
  the missed events_test.go rename, and generated files from the wrong
  templ binary — all fixed.
- The `-tags events` build compiles again: the `presetOption` →
  `serviceOption` rename had missed `events_test.go`, which only that
  build compiles (the plain suite never saw it).
- The codebase passes its own golangci config: 33 findings fixed
  (static sentinels over dynamic errors, filled struct literals, the
  append idiom, camelCase JSON keys on the unreleased wire, wrapped
  census/errgroup errors); CI's golangci pin moved to the fleet's
  v2.16.0.

- `scripts/probe.sh` clean against the flake-built binary: the endpoint
  matrix, brand routes, drain phases, bind-failure classification, and the
  in-flight drain wait all pass (`nix flake check` all-green besides).
- The living docs re-verified against the code (docs-health audit,
  2026-12-30): the deploy sections stripped by the README rewrite are
  re-homed — README "Deploy" (OCI image boot, the GHCR push app, the
  systemd user install) and a rewritten CONTRIBUTING, which still carried
  the archetype's title, image name, and removed scripts; SECURITY.md's
  advisory URL and secret-scanner claim fixed (CI runs gitleaks); the
  template-era CI comment updated; stale cells corrected (FEATURES
  preset-spine probe evidence, ROADMAP done backlog rows, TODO_LIST
  cross-repo tag); AGENTS gained the origin-repoint lesson and the
  dev-mode lint-illusion gotcha.
- The license is MIT everywhere: the LICENSE file was still the
  archetype's proprietary text while the README claimed MIT (owner ruled
  MIT, 2026-12-30) — LICENSE replaced with the MIT text, README links it,
  CONTRIBUTING/SECURITY carry no proprietary claim.
