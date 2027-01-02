# stargazer-log

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="internal/brand/assets/logo.svg">
  <img src="internal/brand/assets/logo-light.svg" alt="stargazer-log" width="300">
</picture>

A small self-hosted dashboard that answers one question about a GitHub
account's public repositories: **who starred what, and when**. GitHub shows
you a repo's stargazers but no dates, and shows you nothing across all your
repos at once; stargazer-log sweeps the GitHub API once, keeps the census,
and renders the fleet-wide history: the newest star events in one feed, the
per-repository rollup beside GitHub's own counts, and the totals that answer
"is anyone watching".

Scaffolded from [go-service-template](https://github.com/LarsArtmann/go-service-template)
(the go-appkit preset spine), so it inherits the fleet's production posture:
graceful drain, health + dashboard, pretty error pages, sd_notify, an
env-switched otel/security/realtime leg set, nix packaging, OCI images.

## Quick start

```bash
# a token raises the API budget from 60 to 5,000 requests per hour;
# GITHUB_TOKEN and GH_TOKEN both work (`gh auth token` prints one)
export GITHUB_TOKEN=$(gh auth token)

go run ./cmd/stargazer-log serve
# → http://127.0.0.1:8080

# the listen address is APP_ADDR (there is no PORT key):
APP_ADDR=127.0.0.1:6666 go run ./cmd/stargazer-log serve
# → http://127.0.0.1:6666

# to view from another device on the LAN, bind a routable address
# (0.0.0.0 or the host's LAN IP) and open the port in the host firewall:
APP_ADDR=0.0.0.0:6666 go run ./cmd/stargazer-log serve
# → http://<host-lan-ip>:6666
```

The first page render sweeps GitHub (about a hundred requests for a
hundred-repo fleet, bounded-concurrent), then serves the census behind its
TTL — re-sweeps happen only when the data is stale, and the ETag cache makes
them mostly free (304s do not count against the budget). Without a token the
service still runs; the dashboard tells you exactly what the missing token
costs and how to fix it.

## What you get

- **Dashboard** (`GET /{$}`): four stat tiles (stars, stargazers,
  repositories, latest star), the newest 100 star events with relative
  timestamps and links to people and repos, and the per-repository rollup —
  GitHub's own star count beside the sweep's events, latest star, and the
  stargazer list. "Sweep again" forces a fresh census.
- **Census API** (`GET /api/stars`): the whole census as JSON, ETag-cached.
- **Sweep command** (`POST /api/sweeps`, body `{}`): force a sweep now and
  answer the fresh census.
- **The preset spine**: `/healthz`, `/readyz`, `/version`, `/api/status`,
  the health dashboard at `/health`, pretty 404s, and the stamped build
  version on every surface.

## Configuration

Everything is env-driven (flag > env > default via the config module):

| Variable                                | Default       | Meaning                                                               |
| --------------------------------------- | ------------- | --------------------------------------------------------------------- |
| `APP_ADDR`                              | `:8080`       | listen address                                                        |
| `APP_GITHUB_OWNER`                      | `LarsArtmann` | the account whose public repositories the dashboard sweeps            |
| `APP_STARS_TTL`                         | `10m`         | how long a served census stays fresh before the next render re-sweeps |
| `GITHUB_TOKEN`                          | —             | personal access token; without one GitHub allows 60 requests/hour     |
| `APP_LOG_LEVEL`                         | `info`        | log level                                                             |
| `APP_LOG_FORMAT`                        | `auto`        | `text`, `json`, or `auto` (json unless stderr is a terminal)          |
| `APP_METRICS_USER` / `APP_METRICS_PASS` | —             | mount Basic-Auth'd `/metrics` when both are set                       |

The preset legs (otel, security profile, realtime) keep their template
grammar: `APPKIT_*` env vars, fail-fast on invalid values.

## Development

```bash
buildflow --build-mode dev   # the gate: build, race tests, lint, nix, docs
go tool templ generate       # regenerate views/ after editing *.templ
nix build .#stargazer-log    # the flake-built binary, brand-stamped
scripts/probe.sh result/bin/stargazer-log   # endpoint + drain probe

# stylesheet (Tailwind v4): rebuild after editing views/*.templ or bumping templ-components
tailwindcss -i css/app.css -o views/static/app.css --minify
GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css check
GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css sync   # after a templ-components bump
```

The foundation is a deliberate decision record: see
[STACK.md](STACK.md) for every dependency's why-this-not-that, and
[docs/DOMAIN_LANGUAGE.md](docs/DOMAIN_LANGUAGE.md) for the vocabulary
(census, sweep, fleet) the code speaks.

## Deploy

The flake builds the OCI image straight from Nix (no Dockerfile) and ships
`Type=notify` systemd units for both managers.

**OCI image** — build, boot, and probe it:

```bash
nix build .#stargazer-log-image                       # the image, content-hash tagged
nix build .#checks.x86_64-linux.image-smoke-archive   # OCI layout at result/layout (<system> = yours)
scripts/image-smoke.sh result/layout                  # boot + endpoint matrix + SIGTERM drain (docker or podman)
skopeo copy oci:result/layout docker-archive:/tmp/stargazer-log.tar:stargazer-log:latest
docker load -i /tmp/stargazer-log.tar
docker run --rm -p 8080:8080 stargazer-log:latest     # manual boot once loaded
```

Publishing is explicit: `nix run .#stargazer-log-image-push` — the same app
the [`image-push.yml`](.github/workflows/image-push.yml) workflow runs on a
`v*` tag or `gh workflow run image-push.yml`. The image lands on
`ghcr.io/larsartmann/stargazer-log` under the content-hash tag and the
12-character commit sha, authenticated by the built-in `GITHUB_TOKEN` (no
secret to configure). The container's `ExposedPorts` is fixed at `8080/tcp`;
keep `:8080` inside containers or update `container.exposedPorts` in
`flake.nix` alongside any `APP_ADDR` change.

**systemd user unit** (no root; the system unit's `DynamicUser=` is refused
under a user manager, which is why the user variant exists):

```bash
mkdir -p ~/.local/bin && nix build .#stargazer-log && cp result/bin/stargazer-log ~/.local/bin/stargazer-log
cp systemd/app-user.service ~/.config/systemd/user/stargazer-log.service
systemd-analyze --user verify systemd/app-user.service   # green once the binary sits at %h/.local/bin/stargazer-log
systemctl --user daemon-reload
systemctl --user enable --now stargazer-log.service      # the deploy step
```

`nix flake check` verifies both units on every run (`systemd-unit-verify`,
`ExecStart` pointed at the flake-built binary).

## License

[MIT](LICENSE)
