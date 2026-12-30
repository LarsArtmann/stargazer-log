# stargazer-log — docs-health audit: 12 findings found, all fixed; LICENSE ruled MIT (status 2026-12-30 18:34)

**Created:** 2026-12-30 18:34 CET · Crush agent session (docs-health skill,
AUDIT mode: BUILD + HARVEST + VERIFY) · backlog basis: this session's harvest
of the 00:33 and 15:45 status reports over the living corpus.

**Scope:** this report VERIFIES, with fresh commands run this session: the
FULL docs-command smoke (`bash scripts/docs-command-smoke.sh` — go
build/vet plain and `-tags events`, dprint check, gitleaks, `go tool templ
--version`, golangci `--version`, `nix flake show --all-systems --json`,
docs-gates, audit-series, ci-nix-out-links, `nix run .#logo -- --check`,
plus every classified row) — RED at session start (3 classified commands
undocumented anywhere), GREEN at close; `docs-gates run .` 10/10 PASS both
before and after every edit (including after the concurrent session's new
17:40 report landed); the smoke `--self-test` clean; `dprint check` clean
after one scoped `dprint fmt` (1 file); `audit-series` clean over 21
reports. It does NOT verify: `nix flake check` re-run over the edited
corpus (26.5 min under load — T-6's problem applies), the race suite (no Go
changed; build+vet ran inside the smoke), the pushed state of today's
commits (the daemon commits locally; this session pushed nothing), a
browser render, or the concurrent session's in-flight work (T-17–T-19, the
17:40 report — observed and routed around, not audited).

---

## a) FULLY DONE

1. **The audit itself**: all seven requested docs plus CONTRIBUTING.md,
   SECURITY.md, STACK.md and LICENSE read end to end, and every concrete
   claim spot-verified against code — the 9 test names FEATURES cites all
   exist (`TestService_SweepsOncePerTTL`, `TestRegister_StarsRouteAnswersIfNoneMatch`,
   …), the FEATURES row-count math is honest (15 = 13 + 1 + 1), config
   keys (`APP_ADDR`, `APP_STARS_TTL`, …), routes (`/api/status`,
   `/api/stars`, `/api/sweeps`) and the `refreshBudget` const all match
   `internal/app/service.go`, `internal/api/routes.go`, `internal/stars/service.go`;
   `ghcr.io/larsartmann/stargazer-log` confirmed via `nix eval
   .#stargazer-log-image.imageName`.
2. **README "Deploy" section created** — re-homes the three
   smoke-classified commands the 2026-12-29 README rewrite (commit
   `b3d575b`, found via `git log -S`) stripped: the OCI image build/boot
   path (`docker run --rm -p 8080:8080`), the GHCR push app
   (`nix run .#stargazer-log-image-push`), and the systemd user install
   (`systemd-analyze --user verify`), each with the exact gate-vetted
   wording.
3. **CONTRIBUTING.md rewritten for THIS repo.** It still carried the
   archetype's identity: wrong title ("Contributing to go-service-template"),
   the removed `scripts/adopter-smoke.sh` documented as a working ritual,
   the wrong image repo (`ghcr.io/larsartmann/app`), a stamp block this
   AGENTS.md doesn't have, and a template-named worktree example. Now:
   the workflow (with the dev-mode lint illusion named), the three smoke
   rituals, the docs-smoke upkeep rule, pre-commit, worktree, and
   publishing with the correct GHCR repo and the push-app mechanism.
4. **The license is MIT everywhere** — the owner ruled MIT in-session. The
   LICENSE file (was the archetype's proprietary text) replaced with MIT
   (Copyright 2026 Lars Artmann), README's License section links it, and
   no PROPRIETARY claim remains in any living doc (the never-rewritten
   `docs/review/libs/` snapshots excepted, correctly).
5. **SECURITY.md repaired**: the advisory URL pointed at
   go-service-template's security advisories — a vulnerability report for
   THIS repo would have gone to the wrong repo; repointed. Its "CI secret
   scanner is planned, not present" claim was false (CI runs
   `gitleaks git . -v --redact` on every push) — corrected with the
   command. "Solo-owner archetype" wording and the stale 2026-11-22 stamp
   updated.
6. **FEATURES.md evidence cell fixed**: "Preset spine" said "probed on the
   template" — stale since the 13/13 probe ran on THIS repo's flake-built
   binary; now it says so.
7. **ROADMAP.md completion state fixed in place**: the intro's stale
   "(T-6…T-13)" range corrected; backlog items 1 (T-1, published) and 3
   (T-7, CI green) struck with evidence instead of deleted (numbering
   preserved — status reports cite it); the addendum now records where
   §f items 51–53 went (51 resolved in-report, 52→T-15, 53→T-16) and that
   item 54's AGENTS half is done.
8. **TODO_LIST.md routing fixed and kept honest**: T-16 now carries the
   cross-repo `(repo: SystemNix)` tag; T-20 (license reconciliation) was
   minted and CLOSED in the same session per the owner's MIT ruling —
   the row is gone, the disposition lives in CHANGELOG. The concurrent
   session's T-17/T-18/T-19 rows were respected, not touched.
9. **AGENTS.md gained the two lessons that bit hardest**: a fleet note
   ("a renamed adopter creates its own repo and repoints `origin` before
   any `git sync`", with the mechanical commands and the
   fresh-lease-before-force-push rule) and a gotcha ("golangci-lint never
   runs in `--build-mode dev`" — the stale-v2.15.0-pin, three-red-runs
   lesson).
10. **CHANGELOG.md**: the missing blank line before `### Fixed` fixed, and
    two Fixed bullets appended (docs re-verification sweep; MIT license
    alignment with the owner ruling and its date).
11. **image-push.yml header de-templated**: "This is a template, and its
    placeholder image should not be republished… (TODO row 5)" became this
    repo's actual policy (explicit v* tag or dispatch; cadence is the
    owner's call).
12. **The gate script's zombie row removed**: `docs-command-smoke.sh` no
    longer classifies the deleted `scripts/adopter-smoke.sh` as a runnable
    NEEDS_RUNTIME command (it had been passing vacuously off the fleet
    note that documents its removal).
13. **Gates green at close**: docs-gates 10/10 PASS, full smoke clean,
    self-test clean, dprint clean, audit-series clean — the corpus now
    holds three same-day reports and still passes freshness, annotate,
    routing and cadence.
14. **docs/DOMAIN_LANGUAGE.md verified clean** — every "where used"
    reference resolves in code (`Fetcher.Fetch`, `repositories`, `fresh`,
    `refreshBudget`, `RepoSummary`, `Summaries`, `Stargazers`,
    `renderDashboard`, `dashboard`, `sweptLine`).

## b) PARTIALLY DONE

15. **Flake-level proof**: every relevant gate ran green directly, but
    `nix flake check` has NOT re-run over the edited corpus — the loaded
    host makes it a 26.5-minute run (T-6's quiet-window problem applies
    here too).
16. **Published state**: the CONTRIBUTING rewrite, LICENSE swap, and CI
    comment edit are locally green but unreviewed by the owner and
    unpushed — CI has not seen the new docs; pushing the workflow-comment
    edit will trigger a ci.yml run (comment-only, expected green, never
    watched).
17. **The status reports carry no inline annotations for this session's
    resolutions**: 15:45 §f item 54 is half-done by this session (the
    AGENTS fleet note landed; the template-README half is upstream,
    repo: go-service-template), and the 15:45 §g license-adjacent question
    (tag timing) is still open — an annotate pass has not run over either
    report.
18. **ROADMAP 55** (pre-push guard refusing archetype-remote pushes from a
    renamed adopter): considered, named as a candidate hook, not designed.
19. **STACK.md** verified current by reading, but its own named
    enforcement (`stack-selection/scripts/stack-drift-check.sh .`) was
    not executed.

## c) NOT STARTED

20. T-4 systemd user unit decision/installation; T-5 per-stargazer view;
    T-6 recorded clean buildflow dev-gate pass on a quiet host; T-8 the
    annotated v0.1.0 tag + release checklist; T-9 coverage floor (75%) and
    the views/api lift; T-10 dashboard screenshot/GIF in the README;
    T-11 GHCR image-push secrets and the first published image; T-12 badge
    archived repositories; T-13 ADRs (census TTL 10m, refresh budget 3m,
    newest-100 cap); T-15 audit `560ab63`'s provenance; T-16 SystemNix
    `allowedTCPPorts` (repo: SystemNix); T-17 dev-gate lint/events/templ
    (the concurrent session's row); T-18 generator inventory
    (templ/govalid/sqlc global-binary vs go.mod-pin drift); T-19 Mac-side
    LAN render check.
21. ROADMAP backlog items 10–50 — history/charts, multi-owner, feed
    paging, webhook ingest, the persistence decision, `/api/repos`,
    benchmarks, fuzzing, multi-arch, the stylesheet revisit — all still
    raw ideas, none refined this session.

## d) TOTALLY FUCKED UP

22. **The near-miss that defines the session: I trusted green gates over
    the actual gate.** At baseline, docs-gates was 10/10 PASS while the
    repo's own docs-command smoke was RED — three classified commands had
    been undocumented since the README rewrite, and both earlier reports
    that day had recorded "docs-command smoke **self-test** clean", the
    weaker half, as if it were the gate. I nearly accepted the same
    evidence; running the FULL script (not the self-test) was the only
    thing that exposed it. The distinction is real: the self-test checks
    the inventory list and FEATURES math; the classified-row check runs
    only in the full local run.
23. **The user's literal glob matched nothing.** `**/2026-0*` selects zero
    files here (the corpus is `2026-12-*`); I silently re-globbed
    `**/*2026*` and read all reports without stating the mismatch — right
    interpretation, undisclosed substitution.
24. **I edited shared living files while another session was actively
    working in the same repo.** TODO_LIST changed under me twice (its
    modtime guard forced re-reads), and a third status report appeared
    mid-audit. No coordination happened; my planned T-17 collided with an
    already-taken T-17 and was caught by re-reading, not by process.
25. **The owner question came late.** The LICENSE-vs-MIT contradiction was
    found early but asked only after CONTRIBUTING was written — which then
    had to be license-neutral until the ruling landed. On a public repo,
    the legal-face question belonged first.
26. **One wasted tool round-trip**: the first question call was malformed
    (single_choice with no choices array) and had to be re-sent as
    free_text.
27. **`nix flake check` and the race suite were skipped** as a docs-only
    change — a defensible scoping (the smoke re-ran build/vet both tags,
    dprint, gitleaks, audit-series, logo check), but the session's own
    lesson is "run the full gate, not a subset", and the flake docs-gates
    leg over the edited corpus was not among the evidence.

## e) WHAT WE SHOULD IMPROVE

28. **Never accept `--self-test` as the smoke.** The full run is the
    contract; the distinction should be recorded where the next session
    reads it (AGENTS battery note or the smoke header — a one-line fix,
    queued below).
29. **Ask owner-blocking questions at audit start** (license, release,
    push), not after the corpus work — sequencing on a public repo should
    put the legal face first.
30. **Check for concurrent sessions before editing shared docs**: a
    `git status` delta plus file mtimes between reads; this repo's daemon
    and parallel agents make every shared file live.
31. **Annotate status reports in the same session that resolves their
    items** (§f halves, §g answers) — history should not need the next
    audit to learn what this session settled.
32. **Prefer gates that re-derive over claims**: the smoke caught what
    four green gates and two same-day reports missed; the same logic says
    the FULL smoke belongs in the flake check, not only its sandbox half.
33. **Before any README rewrite in an adopter, grep the smoke's classified
    list** — the inventory is the contract that survives the rewrite;
    `git log -S` on the removed lines is the archaeology that found this.

## f) Up to 50 things to get done next

Routed: TODO_LIST T-4…T-19 remain the actionable head; ROADMAP backlog
10–50 and addendum 54–55 remain the long list. This report's delta adds
items 1–9; the standing open head follows renumbered.

1. Re-run `nix flake check` over the edited corpus, in a quiet window or
   throttled (T-6's ritual).
2. Push today's doc fixes and watch the first CI run on them (local-only
   until then; the workflow-comment edit triggers ci.yml).
3. Make the FULL docs-command smoke a flake check or CI leg, not only its
   self-test, so the class that hid three undocumented commands for a day
   cannot pass silently again.
4. Add the self-test-vs-full-run distinction as one line in AGENTS.md's
   battery note.
5. Annotate the three 2026-12-30 status reports inline with this session's
   resolutions (item 54's AGENTS half done at the fleet-note commit; the
   license ruling; the MIT fix).
6. Finish ROADMAP 54's upstream half: add "create the new repo and repoint
   origin" to the template README's rename section (repo:
   go-service-template).
7. Design the pre-push guard (ROADMAP 55): refuse pushes when origin is
   the archetype repo in a renamed adopter.
8. Run `stack-selection/scripts/stack-drift-check.sh .` to prove STACK.md's
   enforcement leg.
9. Decide the lint posture (question 3 below): build T-17 (dev-gate
   golangci/events/templ) or document CI-as-lint-bar as the end state.
10. T-6 — record one clean full buildflow dev-gate pass (quiet window or
    `--max-concurrency 2`).
11. T-8 — cut and push the annotated v0.1.0 tag per the release checklist
    (after items 1–2 land).
12. T-9 — coverage floor: add the 75% gate, lift `views`/`api`.
13. T-15 — audit `560ab63`'s provenance (the 8-file daemon diff pushed
    public without review).
14. T-5 — the per-stargazer view (one query over the census).
15. T-12 — badge archived repositories in the rollup (the `Archived` ghost
    field).
16. T-13 — ADRs for census TTL, refresh budget, newest-100 cap.
17. T-19 — the Mac-side LAN render check (needs the user's screen).
18. T-18 — generator inventory: templ, govalid, sqlc global-binary vs
    go.mod-pin drift.
19. T-16 — wire the LAN port into SystemNix `allowedTCPPorts`
    (repo: SystemNix).
20. T-4 — the always-on systemd user unit decision and host.
21. T-11 — GHCR image-push secrets decision and the first published image.
22. T-10 — dashboard screenshot or 10-second GIF in the README.
23. Surface census freshness on the dashboard (humanized FetchedAt stamp).
24. Historical star-trend chart from persisted census history.
25. The persistence decision: SQLite vs append-only JSON (first deliberate
    dependency breach).
26. Page or cap the star feed past the newest-100 render.
27. Star-events feed as JSON/RSS for subscribers.
28. Webhook ingest (GitHub star webhook) instead of polling sweeps.
29. Multi-owner comparison mode.
30. `/api/repos` endpoint for the per-repo rollup JSON.
31. `/api/stargazers/{login}` endpoint (feeds the per-stargazer view).
32. Document the JSON surface (schema or OpenAPI description).
33. "New since last sweep" delta highlighting in the feed.
34. Stargazer profile cards (avatar, repo count) in the feed.
35. Search/filter box over the per-repo rollup; sort controls.
36. Rate-limit budget meter in the UI.
37. Conditional GET for the dashboard HTML (ETag like `/api/stars`).
38. Compression middleware (httputil) for HTML/JSON bodies.
39. Security-header/CSP posture probe of the served pages.
40. Dark-mode rendering verification end to end; accessibility pass
    (landmarks, contrast, focus states).
41. Benchmark `Summaries()` at 10k star events; fuzz the sweep JSON decode
    path; golden-file test for the dashboard HTML.
42. End-to-end test driving the real binary against the fake GitHub.
43. `--all-systems` flake check or a documented linux-only posture;
    multi-arch (aarch64) image build.
44. Revisit the stylesheet posture to satisfy tc-css-check natively
    (retire the documented skip).
45. Fleet-conventional dependency update ritual (flake update cadence);
    re-run the stack-selection review at the first dependency bump.
46. Write the adopter ritual for pulling template updates forward
    (merge-by-reference policy); restore a documented rename ritual to
    replace the deleted rename-smoke script.
47. Token-less UX: retry-aware sweep when the hourly budget resets;
    public demo deployment polish.
48. Prometheus `/metrics` decision (closed-set breach like persistence);
    drain-duration metric.
49. Backup/restore story for accumulated history (with item 25).
50. A census-digest style cross-repo star digest page; star-count badge
    for the GitHub profile README.

## g) Questions I cannot answer myself

1. **Should the FULL docs-command smoke become a flake check or CI leg?**
   It is the only gate that catches undocumented classified commands, and
   it found real rot today that four green gates and two same-day reports
   missed — but it costs minutes (build both tags, gitleaks, flake show)
   and the flake check is already 26 min under load. Sandbox-half-only,
   full-in-CI, or full-in-flake-check?
2. **Cut and push the annotated v0.1.0 tag after this docs batch lands?**
   The repo is public, CI is green, the CHANGELOG's 0.1.0 section is
   honest — but today's LICENSE/MIT change should be pushed first, and
   the release checklist wants a quiet machine window with the owner
   doing the push. Tag now, or after T-15/T-17?
3. **Which lint posture is the intended end state:** T-17 (make the dev
   gate run golangci-lint, the events build and the templ regen check
   locally) or CI-as-the-lint-bar (today's new AGENTS gotcha documents
   exactly that status quo)? One of them makes the other a documented
   non-goal.
