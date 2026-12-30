# stargazer-log — CI green: four roots found, all fixed (status 2026-12-30 17:40)

**Scope:** this report VERIFIES, with fresh commands at HEAD `063cd84`
(tree clean): CI run 52790074865 on `999f58a` concluded **success** (the
full workflow: build/vet/test, the events-tagged build, lint at the
fleet's golangci v2.16.0, the templ regen drift check, the OCI image
build); `go test -race -count=1 ./...` → 6 packages ok and
`go test -tags events` → 7 ok, `golangci-lint run ./...` → **0 issues**,
`go tool templ generate` reproduces the committed `views/` byte-for-byte
(REGEN-CLEAN), the docs gates run FRESH/ANNOTATE-CLEAN/cadence-HEALTHY
over both status reports, and the docs-command smoke self-test is clean.
Earlier in this session segment, verified live: `APP_ADDR=127.0.0.1:6666`
serve (200s, clean drain, port freed), the LAN listener answering 200 via
the LAN IP, the nixos-fw tcp/6666 accept rule in the chain, and
`go-service-template` master at `62e2113` (GitHub API). NOT verified:
the dashboard rendering in a browser on the Mac (the LAN path needs the
user's screen — server, bind, and firewall are all verified from here);
a recorded `buildflow --build-mode dev` exit-0 pass (T-6 — and see d/8:
dev mode does not run the linter at all); the coverage floor (73.9% at
`db10740`, T-9); the provenance of daemon commit `560ab63` (T-15); the
persistence of the firewall rule (T-16, runtime-only until SystemNix);
the v0.1.0 tag (T-8); GHCR image publication (T-11).

---

## a) FULLY DONE

1. **CI is green end to end** on the public repo — run 52790074865 on
   `999f58a`, success, all jobs. The repo now has a real passing pipeline
   instead of a claimed one.
2. **Four distinct CI failure roots found and fixed**, in order:
   a stale lint pin (CI installed golangci-lint v2.15.0 against the
   fleet's v2.16.0 — bumped in `0a03dae`); 33 genuine lint findings
   under the repo's own config (contextcheck ×3, err113 ×2,
   exhaustruct_v5 ×10, makezero ×4, tagliatelle ×6, varnamelen ×3,
   wrapcheck ×4, nonamedreturns ×1 — fixed across 7 files: static
   sentinels `errNoSweepData`/`errMalformedRepoName`, fully-filled
   literals, the append idiom, camelCase JSON keys on the unreleased
   wire, wrapped census/errgroup errors, reasoned nolint where templ's
   render-time context fights the rule); the events-tagged build failing
   to compile (the `serviceOption` rename missed `events_test.go` —
   `configure(&preset)` → `configure(&preset, nil)`, invisible to the
   plain suite); and templ generator drift (committed output from the
   global v0.3.1123 binary, CI regenerates with the v0.3.1118 pin —
   regenerated with `go tool templ`, `999f58a`).
3. **The generator-version footgun is written down**: AGENTS gotchas now
   say generated `views/*_templ.go` must come from `go tool templ`, never
   the global binary (buildflow's templ-generate step calls the global
   one).
4. **Publishing and the accident repair are complete and holding**: the
   public repo pushed through `063cd84` with CI green;
   `go-service-template` master restored to `62e2113` (API-verified
   again today).
5. **The operator docs are honest and complete**: `APP_ADDR` (no `PORT`
   key), the signoz `:8080` collision, the LAN firewall recipe with the
   nixos-fw allowlist explanation and the 5-second-drain explanation —
   README quick start plus three AGENTS gotchas.
6. **The bookkeeping is current**: TODO_LIST T-1/T-7/T-14 closed into
   CHANGELOG, T-15/T-16 opened, T-4…T-13 standing; the 15:45 status
   report carries two corrections and a struck item with run evidence;
   freshness, annotate, and cadence gates all green over the corpus.
7. **The suite is green in both build modes at the pushed tip**: 6
   packages plain, 7 under `-tags events`, vet clean in both, and the
   templ regen reproduces committed output byte-for-byte.

## b) PARTIALLY DONE

8. **The local gate's coverage of CI's checks is partial**: dev mode
   runs tests, vet, treefmt, docs gates and nix — but golangci-lint is a
   not-applicable step in `--build-mode dev`, the events-tagged build is
   not compiled by the plain suite, and the templ regen check lives only
   in CI. Everything CI caught this session, local gates could not have.
   Closing that gap is T-17 (new this report).
9. **LAN access works from the host's side only**: bind, listener, and
   firewall rule verified here; the Mac-side render is the user's
   confirmation, still outstanding.
10. **The firewall rule is runtime-only** (dies at the next
    `nixos-rebuild switch`); the persistent SystemNix change is T-16.
11. T-6 (recorded buildflow exit-0 pass), T-9 (coverage floor, 73.9%),
    T-12 (`Repo.Archived` ghost field), T-13 (ADRs) — unchanged.
12. **Dependabot's otel PRs** opened on the new repo during the accident
    window; their CI runs were red before the fixes and are presumably
    green now — not re-checked, and merging them is a dependency decision
    (otel is on the STACK.md ledger's inherited set).

## c) NOT STARTED

13. T-15: the `560ab63` provenance audit (8 internal files pushed public
    in the accident window, verified green but never reviewed).
14. T-4 systemd decision; T-5 per-stargazer view; T-8 the annotated
    v0.1.0 tag; T-10 README screenshot/GIF; T-11 GHCR publication;
    ROADMAP backlog items 1–56 (persisted history, charts, webhooks,
    feeds, compression, multi-arch, a11y, dark mode, and the rest).

## d) TOTALLY FUCKED UP

8. **The local "gate" was a mirage for lint, the events build, and templ
   drift.** Across four sessions I reported `buildflow --build-mode dev`
   results as fleet-standard coverage while dev mode never runs the
   linter, never compiles the events tag, and never checks templ
   regen — every one of CI's four failure classes was invisible to it.
   The green local gates before the first push were true statements about
   the wrong set of checks.
9. **I announced the lint pin as the CI fix before the run proved it** —
   the report correction had to walk it back (pin necessary, not
   sufficient; 33 real findings plus the compile break followed).
   Verify, then announce; the watch command I ran afterwards is the
   order it should have been in.
10. **Three rounds burned on silent no-op edits**: python `str.replace`
    without assertions against dprint-realigned table text — replace is
    silent when the anchor misses, and I broke my own exact-match
    discipline. The fix (assert-anchored patches, verified by grep in
    the same command) is what I should have done the first time.
11. **The first force-push lease was stale** (template master had moved
    `ac5acb3` → `9fb2842` between the user's paste and my push) — the
    lease correctly rejected; re-fetch the remote tip immediately before
    any force operation, never trust a minutes-old paste.
12. **Unreviewed daemon commits rode onto the public repo** during the
    repair (`560ab63`, 8 internal files) — green suite, unknown
    provenance, still unaudited (T-15).
13. **The accident itself** (the stale origin that `git sync` pushed onto
    the template) remains the segment's founding mistake — covered in
    the 15:45 report d/13–14; the durable fix (repoint-origin step in
    the rename ritual, a pre-push guard) is still only a ROADMAP row.

## e) WHAT WE SHOULD IMPROVE

14. **Make the dev gate approximate CI**: add golangci-lint, a
    `-tags events` build, and a templ regen drift check to dev mode (or
    accept and document that CI is the only place they run — but then
    watch CI on every push, before declaring anything). T-17.
15. **Generator discipline**: every generator (`templ`, and check
    `govalid`, `sqlc` in CI steps) must run through the go.mod pin, not
    a global binary — CI's drift checks are the tripwire, but the drift
    should never be created. T-18 for the audit.
16. **First-push ritual**: publish is not done when `git push` succeeds —
    it is done when the first CI run is green. Watch it as part of the
    publish step.
17. **Assertions around every scripted edit** (see d/10): the edit tools
    exist for this; python string surgery is for when they don't fit,
    and then asserts are mandatory.
18. **Keep the annotation ritual**: the 15:45 report's two corrections
    and struck item cost minutes and bought an honest record — corrections
    in place beat silent rewrites.

## f) Up to 50 things to get done next

Routed: items 1–56 live in ROADMAP ("Backlog" + "Backlog addendum") with
their actionable heads in TODO_LIST (T-4…T-13, T-15, T-16, minus closed
T-1/T-7/T-14). This report adds three new rows (T-17…T-19); the numbered
delta below continues from 57.

57. Add golangci-lint, a `-tags events` build, and a templ regen drift
    check to the dev-mode gate, so local catches what CI catches (T-17).
58. Audit the generator inventory (templ, govalid, sqlc) for
    global-binary vs go.mod-pin drift (T-18).
59. Confirm the dashboard renders on the Mac over LAN (T-19 — needs the
    user's screen).
60. Wire the LAN port into SystemNix `allowedTCPPorts` (T-16, carried).
61. Audit `560ab63`'s provenance and diff (T-15, carried).
62. Cut the annotated v0.1.0 tag (T-8, carried; owner pushes).
63. Raise the coverage floor to a 75% gate (T-9, carried).
64. README screenshot/GIF (T-10, carried).
65. GHCR image publication decision (T-11, carried).
66. Decide the always-on systemd user unit (T-4, carried).
67. Build the per-stargazer view (T-5, carried).
68. Badge archived repositories in the rollup (T-12, carried).
69. ADRs for census TTL, refresh budget, newest-100 cap (T-13, carried).
70. Triage/merge Dependabot's otel PRs (see b/12).
    71–106. The remaining ROADMAP backlog rows 10–50 carried unchanged
    (persisted history, sparklines, SSE feed, multi-owner, release
    correlation, thank-your-stargazers view, delta highlighting,
    profile cards, search, sort, dark mode, a11y, budget meter,
    conditional HTML GET, compression, security-header probe, obs
    logging, drain metric, `/api/repos`, `/api/stargazers/{login}`,
    schema docs, `Summaries()` benchmark, JSON decode fuzz, golden-file
    HTML test, binary-vs-fake-GitHub e2e, `--all-systems` check,
    multi-arch image, stylesheet posture, dependency ritual, ADRs,
    stack re-review, adopter ritual, rename-smoke replacement, badge
    service, public demo, retry-aware token-less UX, `/metrics`
    decision, history backup, cross-repo digest, rename-step docs,
    pre-push guard).

## g) Questions I cannot answer myself

107. **Does `http://192.168.1.150:6666` load on your Mac now?** Every
     host-side link in the chain verifies green; the last hop is your
     screen, and if it still fails I need the Mac's exact error to
     separate DNS/ARP/VPN causes from the ones I fixed.
108. **`560ab63`'s provenance**: do you know which session left those
     eight internal files dirty (they touch `service.go`, `fetch.go`,
     `stars.go`, `load_test.go` and friends), or do you want me to audit
     the diff against its claimed purpose?
109. **Tag `v0.1.0` now?** CI is green and the CHANGELOG section exists;
     the release checklist wants a quiet machine window and your push.
     Cut it today, or let the repo soak?
