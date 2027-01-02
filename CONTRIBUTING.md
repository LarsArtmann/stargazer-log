# Contributing to stargazer-log

Owner-driven repo: changes come from Lars's sessions (the auto-commit daemon
commits alongside) and from issues. This repo is an adopter of
[go-service-template](https://github.com/LarsArtmann/go-service-template),
so the archetype's rename/refresh rituals live there. What follows is the
workflow for changing THIS codebase — and one adopter lesson it cost a
published accident to learn: a renamed adopter must create its own repo and
repoint `origin` before any `git sync` (see the AGENTS.md fleet notes).

## The workflow

1. Read [AGENTS.md](AGENTS.md) first — the layout, commands, and gotchas
   are the contract every change must respect.
2. Make the change.
3. Run the gate:

   ```bash
   buildflow --build-mode dev
   ```

   It wraps build, race tests, the Nix build (including the OCI image),
   treefmt, and the docs gates. Green is the merge bar. Read verdicts from
   this full run, never from a single step: on a clean tree
   `buildflow -s <step>` scans nothing, and its `--fix` can come back from
   the result cache without writing — force a fix with
   `--no-result-cache-for <step>`. Note the dev-mode illusion:
   golangci-lint is a not-applicable step in this mode, so lint findings
   surface only in CI (which pins the fleet's golangci version) — see the
   AGENTS gotcha.

4. Watch CI on the push: build/vet/test (plain and `-tags events`),
   golangci-lint at the fleet pin, the templ regen drift check, and the OCI
   image build. CI is where the lint bar actually lives.

## The smoke rituals

Three repeatable proofs, one per deploy path; run the one your change
touches, all three after a template train is pulled forward. A `/version`
stamp mismatch fails the probe — that is the point: a binary whose stamp
does not name the commit under test is not evidence.

```bash
go build -o stargazer-log ./cmd/stargazer-log
scripts/probe.sh ./stargazer-log                    # endpoint matrix + drain + edge cases
PROBE_EXPECT_VERSION="{\"version\":\"$(git rev-parse HEAD)\"}" \
  nix build . && scripts/probe.sh result/bin/stargazer-log   # flake binary: exact stamp
scripts/probe.sh --edge result/bin/stargazer-log    # just bind-failure + drain-under-load
scripts/image-smoke.sh                              # OCI image: build, boot, endpoint matrix, drain
nix build .#checks.$(nix eval --raw --impure --expr 'builtins.currentSystem').image-smoke-archive
bash scripts/image-smoke.sh result/layout           # daemonless form: boot the OCI layout
scripts/systemd-smoke.sh                            # systemd: transient unit, READY, watchdog, STOPPING, drain
bash scripts/docs-command-smoke.sh                  # every classified command is documented or runs clean
bash scripts/docs-command-smoke.sh --self-test      # sandbox-safe half: inventory + FEATURES row count
python3 scripts/audit-series.py                     # the 21 library audit reports: count, headers, scores, dashboard
python3 scripts/ci-nix-out-links.py --self-test     # CI out-link guard: the regression fails, the real workflows pass
GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css check  # stylesheet inputs + scan wiring
```

The docs-command smoke is also a flake check, so a command added to a living
doc without an inventory row turns the gate red. Its upkeep rule: a new
command lands in exactly one class in `scripts/docs-command-smoke.sh`.

The out-link guard has the same shape: a workflow step that reads a
`nix build` link (`result` or an `--out-link` name) which two earlier
builds in the same job produced fails CI, so build an artifact that a later
step reads with its own `--out-link`. The regression that motivated it
(run 47264562905, `archive not found: result/layout`) is its first
self-test case.

## Pre-commit hook (optional)

`buildflow precommit install` gives a clone a pre-commit lane: go build/vet
of the touched modules, the docs check and BuildFlow's `pre-commit` mode with
auto-fix, 12-16 s per commit. The merge bar stays CI plus
`buildflow --build-mode dev`. Do not install it in the main checkout: with
the auto-commit daemon active the tree is rarely clean. Use it in a clean
clone or a per-task worktree.

Mapped 2026-12-03:

- The lane has no gofmt step: badly formatted Go is accepted; Go that does
  not compile is refused with the tree intact.
- When an auto-fixed staged file coexists with an unstaged tracked edit or
  an untracked file, the hook stashes those, fixes, and the stash restore
  conflicts (`CONFLICT (add/add)` or `(content)`). The commit fails with
  `error: Error building trees`, the unrelated change ends up staged and the
  stash is kept ([BuildFlow #133](https://github.com/LarsArtmann/BuildFlow/issues/133)).
- Recovery: `git restore --ours --worktree -- <file>`, `git add <file>`,
  `git restore --staged <unrelated-file>`. `git stash pop` is not the remedy.

## Worktree workflow

The auto-commit daemon commits the main checkout every few minutes. Work in
a worktree so your commits carry real messages — and commit each verified
unit at once anyway: the daemon also scans worktree directories under
`~/projects` and will make per-file heuristic commits of anything left
dirty (observed 2026-12-15).

```bash
git worktree add ../stargazer-log-<task> -b wt/<task> master
# ... edit, buildflow --build-mode dev, docs-gates run ., git commit ...
git rebase master                            # inside the worktree
git merge --ff-only wt/<task>                # in the main checkout
```

## Publishing the image

Publishing is explicit: push a `v*` tag, or run
`gh workflow run image-push.yml`. Both paths run the flake's own push app
(`nix run .#stargazer-log-image-push`), so CI owns the credentials instead of
the developer machine: the built-in `GITHUB_TOKEN` carries `packages: write`,
and no secret is configured. The image lands on
`ghcr.io/larsartmann/stargazer-log` under the content-hash tag and the
12-character commit sha. To verify a publish, pull the sha tag back and
boot it:

```bash
skopeo copy docker://ghcr.io/larsartmann/stargazer-log:<12-char-sha> oci:/tmp/pulled-layout
bash scripts/image-smoke.sh /tmp/pulled/layout <full-sha>
```
