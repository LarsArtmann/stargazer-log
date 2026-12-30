## Symptom

In stargazer-log (renamed adopter), the 2026-12-29 README rewrite dropped
three commands the smoke classifies — `docker run --rm -p 8080:8080`,
`nix run .#<pname>-image-push`, `systemd-analyze --user verify` — from
every living doc. Every gate stayed green for a day: `--self-test` clean,
`nix flake check` green, docs-gates green, and two same-day status reports
recorded "docs-command smoke self-test clean" as if that were the gate.
The full local run (`bash scripts/docs-command-smoke.sh`) failed 3
classified rows when it was finally run on 2026-12-30. Evidence:
[stargazer-log docs-health audit report](https://github.com/LarsArtmann/stargazer-log/blob/master/docs/status/2026-12-30_18-34_docs-health-audit-twelve-findings-mit.md).

## Root cause (source)

`scripts/docs-command-smoke.sh` at `62e2113` checks two different
contracts in two modes. `--self-test` (line 72) — the mode the flake check
runs, because it is sandbox-safe — verifies only the INVENTORY list
(line 86, 11 commands) and the FEATURES row-count math. The `classified
NEEDS_RUNTIME` / `MUTATING` checks (lines 148–165) run only in the full
local mode. But the check they run is `grep -qF` over the living docs
(lines 52–70): pure text matching, no runtime, no network — sandbox-safe
by construction. The flake-level half enforces half the contract for no
reason it still has.

## Fix

- [ ] Run the classified rows inside `--self-test` too (the grep loop is
      already hermetic); the full local mode keeps its extra job: actually
      executing the RUN_SAFE list.

## To verify

In a scratch clone, delete one classified command from a living doc:
today `nix flake check` stays green; after the fix it goes red the same
way the full run already does.

💘 Generated with Crush
