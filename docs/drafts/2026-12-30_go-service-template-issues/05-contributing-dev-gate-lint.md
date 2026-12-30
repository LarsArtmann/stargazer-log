## Symptom

Stargazer-log's first CI runs were red with 33 lint findings under the
repo's own golangci config (contextcheck ×3, err113 ×2, exhaustruct_v5
×10, makezero ×4, tagliatelle ×6, varnamelen ×3, wrapcheck ×4,
nonamedreturns ×1), a broken `-tags events` build, and templ regen drift —
while every local `buildflow --build-mode dev` run was green. The stale
CI lint pin (v2.15.0 against the fleet's v2.16.0) made it three red runs
before green. The evidence is public: stargazer-log's
[CHANGELOG](https://github.com/LarsArtmann/stargazer-log/blob/master/CHANGELOG.md)
and its 2026-12-30 status reports. A green dev gate reads as lint proof
today; it is not.

## Root cause (source)

CONTRIBUTING.md at `62e2113`, lines 16–19:

> It wraps build, race tests, golangci-lint, the Nix build (including the
> OCI image), treefmt, and the docs gates. Green is the merge bar.

In `--build-mode dev`, golangci-lint is a not-applicable step — it never
runs. The same gap covers the events-tagged build and the templ regen
check, which the dev mode also skips and CI catches.

## Fix

- [ ] Correct the sentence: name what dev mode actually runs, and state
      that golangci-lint, the `-tags events` build, and the templ regen drift
      check are CI legs.
- [ ] Or make the claim true by running them in dev mode too — that is the
      stargazer-log TODO T-17-shaped fix and costs local time on every gate
      run, so it is the owner's call which side wins; the doc must match
      whichever it is.

## To verify

Introduce a lint finding in a scratch clone: the documented path (CI-only,
or local too) is what actually catches it.

💘 Generated with Crush
