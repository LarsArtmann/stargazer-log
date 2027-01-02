# Agent Notes

Production posture: go-appkit preset spine + cmdguard CLI, scaffolded from
go-service-template on 2026-12-28. The service answers one question: who
starred any of `APP_GITHUB_OWNER`'s public repositories, and when.

## Docs map — each doc owns one thing

| File                      | Owns                                                                     |
| ------------------------- | ------------------------------------------------------------------------ |
| `README.md`               | What the app does, quick start, configuration, development               |
| `STACK.md`                | The dependency decision record; every first-party require has a row here |
| `FEATURES.md`             | What ships, with honest per-feature status                               |
| `TODO_LIST.md`            | Open bounded work only (never completed items)                           |
| `ROADMAP.md`              | Long-term direction and raw ideas, not tasks                             |
| `CHANGELOG.md`            | Dated history of what changed                                            |
| `docs/DOMAIN_LANGUAGE.md` | The app's vocabulary (census, sweep, fleet) — verify terms against code  |
| `docs/decisions/`         | Architecture decision records: decision, alternatives, reopen conditions |

## Layout

| Path                        | Content                                                                                         |
| --------------------------- | ----------------------------------------------------------------------------------------------- |
| `internal/stars/stars.go`   | Domain: `RepoName`, `Login`, `Star`, `Repo`, `Snapshot`, `RepoSummary` + derived views          |
| `internal/stars/fetch.go`   | The GitHub sweep over go-github-kit: repos (forks dropped), then stargazers, bounded-concurrent |
| `internal/stars/service.go` | The census behind its TTL: coalescing refresh, refresh budget, the exported `Provider` seam     |
| `internal/app/service.go`   | The composition root: Config (env-driven), `newStars`, `newService`, the `serviceOption` seam   |
| `internal/api/routes.go`    | JSON surface: `GET /api/status`, `GET /api/stars` (ETag-cached), `POST /api/sweeps` (bind `{}`) |
| `views/`                    | The appshell shell + the dashboard page (`dashboard.templ`, glue in `dashboard.go`)             |
| `views/stylesheet.go`       | Embedded compiled Tailwind stylesheet served at `GET /app.css` (ETag + no-cache)                |
| `css/`                      | Tailwind v4 entry (`app.css`) + the `tc css sync`-stamped library classes/CSS inputs            |
| `cmd/stargazer-log/`        | The cmdguard entry: `serve` over `app.Serve`                                                    |

## Commands

```bash
buildflow --build-mode dev      # the gate: build, race tests, golangci-lint, nix, treefmt, docs-gates
go test ./... -race -count=1    # the suite alone
go tool templ generate          # after editing views/*.templ — generated files are committed
tailwindcss -i css/app.css -o views/static/app.css --minify   # after editing views/*.templ or bumping templ-components
GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css check  # synced inputs + scan wiring gate
GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css sync   # after bumping templ-components
nix build .#stargazer-log       # flake-built binary (vendorHash.nix is maintained; never paste hashes)
nix run .#logo                  # regenerate brand assets after changing app.Name; logo-drift gates drift
scripts/probe.sh result/bin/stargazer-log      # endpoint matrix + drain phases on the flake-built binary
```

The full verify battery (the docs-command smoke keeps this inventory honest
— every row here must stay in a living doc):

```bash
go build ./...
go vet ./...
nix build .#stargazer-log-image
docs-gates run .
docker load
scripts/image-smoke.sh
scripts/systemd-smoke.sh
gh workflow run image-push.yml
buildflow precommit install
nix run .#logo
GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css check
GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc doctor
GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css sync
tailwindcss -i css/app.css -o views/static/app.css --minify
systemd-run
```

## Gotchas (each one bit once)

- **The listen address is `APP_ADDR`, and there is no `PORT` key.** The
  config grammar is explicit keys only (`config.Load`: env tags on the
  struct), so `PORT=6666` is silently ignored and appkit's default
  `:8080` binds. On the dev host `:8080` is permanently held by the
  signoz service — run `APP_ADDR=127.0.0.1:6666 ... serve` instead.
- **LAN access is a firewall question, not an app question.** Binding
  `0.0.0.0` or the LAN IP is enough for the server, but the dev host's
  nixos-fw allowlist (22/53/80/443/853/51820) rejects every other inbound
  port, so a LAN client gets connection-refused while local curls return
  200. Runtime open: `sudo iptables -I nixos-fw 5 -p tcp --dport 6666 -j
  nixos-fw-accept` (lost on the next nixos switch); persistent: add the
  port to `networking.firewall.allowedTCPPorts` in the host's nix config.
  Also: Ctrl+C waits out the preset's 5 s drain delay by design — the
  extra ^C presses do nothing but queue.
- **Generated `views/*_templ.go` must come from `go tool templ` (the
  go.mod pin), never the global `templ` binary.** The two produce
  different import groupings, and CI's regen drift check regenerates
  with the pin — buildflow's templ-generate step calls the global
  binary, so every templ edit it processes needs a `go tool templ
  generate` pass before commit.
- **`views/static/app.css` is committed generator output, and `/app.css`
  is served from it.** The shell's `<link rel="stylesheet" href="/app.css">`
  is the layout default; without the route it falls through to HTML and the
  browser refuses it as `text/html`. Rebuild the artifact after editing
  `views/*.templ` or bumping templ-components; `nix build .#checks.<system>.css-drift`
  fails when it is stale. After a templ-components bump, run `tc css sync`
  so the stamped class corpora in `css/` move with the pin (`tc css check`
  gates both).
- **golangci-lint never runs in `--build-mode dev`** — the step is
  not-applicable there, so a locally green gate says nothing about lint.
  Findings surface only in CI, which pins the fleet binary's version
  (`ci.yml`): keep that pin in step with the local golangci (a stale
  v2.15.0 pin cost three red runs over 33 findings the dev gate never
  showed, 2026-12-30).
- **cmdguard derives the CLI root command from `Name`'s first word.** A
  multi-word `Name` ("Stargazer Log") breaks the pinned unknown-verb test
  ("Stargazer serve" instead of "stargazer-log serve"). Keep `Name` a single
  token; the display surfaces (title, nav) use it verbatim.
- **A `Config` built by hand carries empty strings** where `Load` would have
  resolved tag defaults. `newStars` falls back to `defaultGitHubOwner` /
  `defaultStarsTTL`; the consts live beside the struct tags they mirror.
- **The census test seam is `withCensus`** (a `serviceOption`): any app test
  that GETs `/` or `/api/stars` MUST pass `withCensus(&fixtureCensus{...})`
  (`census_test.go`), or it sweeps real GitHub. `internal/stars`' own tests
  run against an httptest fake via `WithBaseURL`, never the network.
- **templ swallows whitespace at component boundaries**: text ending before
  an `@component` call on the next line renders joined. Keep text and child
  components on one line when a space matters (see `sweptLine`).
- **`exhaustruct` does not lint `.templ` files** — component props literals
  there need no `//nolint:exhaustruct_v5`, unlike the Go wiring.
- **The version stamp** must stay a `const`-initialized `var` (ldflags `-X`);
  every surface (title, `/api/status`, index page) is pinned to carry it.
- **The one-sentence sweep semantics:** the sweep drops forks, skips
  zero-star repos, excludes untimestamped stars from the event list (GitHub's
  own count stays on the repo), and keeps events from repositories that left
  the public list.

## Error contract

- Boot failures are `errorfamily` Rejections (`stars.ttl_invalid`,
  `stars.ttl_nonpositive`, `app.metrics_credentials_incomplete`) before the
  listener binds.
- A failed sweep is transient: the page renders the last good census beside a
  warning (cause included — it names the fix), the API answers the family
  default without the raw cause, never leaking internals.
- A missing token is NOT an error: `stars.NewFetcher` degrades to
  unauthenticated and the page renders the token hint. The kit's typed
  `ErrAuthRequired` is the branch point.

## Fleet notes

- **A renamed adopter creates its own repo and repoints `origin` before
  any `git sync`.** This repo's first sync fast-forwarded the whole
  adopter history onto `go-service-template`'s public master (repaired
  2026-12-30 by an approved force-push; the checklist upstream never said
  "create the repo, set origin"). Mechanical form, before the first sync:
  `gh repo create LarsArtmann/<name> --public` then
  `git remote set-url origin git@github.com:LarsArtmann/<name>.git`.
  Re-fetch the remote tip immediately before any force-push — leases are
  only as fresh as your expectation.
- `scripts/adopter-smoke.sh` was removed: it only ever renames a clone of
  the archetype and refuses in a renamed adopter (template README doctrine).
- The template's docs corpus (status reports, drafts, planning scratch) was
  removed with the scaffold: it is the archetype repo's own history, and a
  renamed adopter starts a clean corpus (adopters re-clone, never merge —
  the same doctrine the refresh ritual follows).
