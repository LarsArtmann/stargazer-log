# stargazer-log — published, template accident repaired, APP_ADDR + firewall taught (status 2026-12-30 15:45)

**Scope:** this report VERIFIES, with fresh commands run today at HEAD
`0a03dae` (docs landed `68fc298` before the CI pin commit): the full race
suite green at `9fb2842` (`go test -race -count=1 ./...`, 6 packages, plus
`go vet` clean — the two late daemon commits `560ab63`/`9fb2842` are
covered by it), `nix flake check` all-green at `8afe067` (this morning,
26.5 min under load), a live `APP_ADDR=127.0.0.1:6666` serve (GET `/` and
`/api/status` → 200, clean shutdown, port freed), the LAN listener
`192.168.1.150:6666` up and answering 200 via the LAN IP locally, the
nixos-fw accept rule for tcp/6666 present in the chain, the new public
repo `LarsArtmann/stargazer-log` pushed (`2fb1a4a` → `68fc298`, topics
set) and `go-service-template` master restored to `62e2113` (verified via
the GitHub API), the docs-command smoke self-test clean, and the CI lint
version mismatch diagnosed (CI pinned golangci-lint v2.15.0, the local
fleet binary is v2.16.0 — CI flagged ~34 findings across 10 files that
the local gate does not; the pin was bumped to v2.16.0 in `0a03dae`).
It does NOT verify: CI green on `0a03dae` (the run was in_progress at
report time), the provenance of daemon commit `560ab63` (8 internal files
landed public without review — see d/31), a Mac-side browser render (the
user's side of the LAN path), a recorded `exit 0` buildflow pass (T-6),
the coverage floor (73.9% at `db10740`, T-9), the v0.1.0 tag (T-8), and
the persistence of the firewall rule (runtime-only until SystemNix lands
it, T-16).

---

## a) FULLY DONE

1. **The repo is published**: `github.com/LarsArtmann/stargazer-log`
   created public, `origin` repointed from the stale
   `go-service-template` URL, master pushed, topics set
   (go, github, stars, dashboard, http). T-1 closed.
2. **The template accident is repaired**: the entire renamed adopter
   history that `git sync` fast-forwarded onto
   `LarsArtmann/go-service-template`'s master was removed by
   `git push --force-with-lease=refs/heads/master:9fb2842 …62e2113:master`
   (approved); the API confirms the template's master is `62e2113`, its
   own history, dependabot branches untouched.
3. **The `PORT=6666` mystery root-caused and documented**: there is no
   `PORT` key — the config grammar is explicit keys only
   (`internal/app/service.go` env tags); the address key is `APP_ADDR`
   (default `:8080`, permanently held by signoz on this host). README
   quick start and AGENTS gotchas now say so.
4. **LAN access root-caused and opened**: the bind was fine (200 via the
   LAN IP locally); the nixos-fw allowlist (22/53/80/443/853/51820) was
   rejecting inbound 6666 — diagnosed with `sudo iptables -L nixos-fw`,
   opened with a runtime `-I nixos-fw 5 … dport 6666 -j nixos-fw-accept`
   rule (verified in the chain), recipe documented in README + AGENTS
   (including the 5 s drain delay that made the extra ^C presses look
   like a hang).
5. **The suite is green at the pushed tip**: race suite + vet at
   `9fb2842`; the docs commits after it touch markdown only.
6. **CI lint parity diagnosed and pinned**: CI installs golangci-lint
   v2.15.0, the fleet binary is v2.16.0 — CI's ~34 findings
   (contextcheck, err113, exhaustruct_v5 across `fetch.go`, `routes.go`,
   `dashboard.go`, `stars.go`…) do not reproduce locally. `ci.yml` now
   pins v2.16.0 (`0a03dae`).
7. Carry-over, all still true: the product (census, dashboard, API,
   CLI), the scaffold rename, `nix flake check` all-green, probe clean,
   docs corpus fresh, meta registration.

## b) PARTIALLY DONE

8. **CI green**: the parity fix is pushed; the run on `0a03dae` was
   still in progress at report time. If v2.15.0's findings are real
   (not version noise), they will come back under stricter analysis —
   T-14 keeps the verification open.
9. **The firewall rule is runtime-only**: it dies on the next
   `nixos-rebuild switch`. The persistent fix
   (`networking.firewall.allowedTCPPorts` in the SystemNix host config)
   is not wired — T-16, and it is the owner's host-config decision.
10. **The daemon commits `560ab63`/`9fb2842`** (8 internal files + a
    flake.lock bump) landed on the new public repo inside the accident
    window and were verified green by the suite but never reviewed —
    T-15. `560ab63` touches `internal/app/service.go`, `fetch.go`,
    `stars.go`, `load_test.go` (+34/−17); its provenance (which session's
    uncommitted work) is unidentified.
11. T-6 (a recorded `exit 0` buildflow pass on the loaded host), T-9
    (coverage floor, 73.9%), T-12 (`Repo.Archived` ghost field),
    T-13 (ADRs) — unchanged from the 00:33 report.

## c) NOT STARTED

12. T-4 systemd user unit decision; T-5 per-stargazer view; T-8 the
    annotated v0.1.0 tag + release checklist (the public repo has no
    tags yet); T-10 README screenshot/GIF; T-11 GHCR image publication;
    ROADMAP backlog items 10–50 (history, charts, webhooks,
    persistence, feeds, multi-arch…).

## d) TOTALLY FUCKED UP

13. **The publish accident itself**: the scaffold rename never repointed
    `origin`, so `git sync` fast-forwarded 100+ adopter commits onto the
    public template's master, visible to every watcher and scanned by
    GitHub's dependabot (a "7 moderate vulnerabilities" banner greeted
    the accidental push). This is the session's real failure, and it is
    shared: the user ran the sync, but the rename checklist (and this
    repo's AGENTS fleet notes, written by me) never said "create the new
    repo and set origin" — T-1 said "publish" without the mechanical
    steps, and I read `git status` repeatedly without once looking at
    `git remote -v`.
14. **My first force-push lease was stale**: I expected the template at
    `ac5acb3` (the tip from the user's paste) but the daemon had already
    added `560ab63`/`9fb2842`; the `--force-with-lease` correctly
    rejected and cost one round-trip. Lesson: re-fetch the remote tip
    immediately before any force-push, not from a minutes-old paste.
15. **I hit the documented shell trap**: killed the leftover `go run`
    child with the tool shell's `kill` builtin (exit 1, no signal) — the
    global AGENTS documents this exact trap and the absolute
    `/run/current-system/sw/bin/kill` fix. One wasted attempt.
16. **Unreviewed commits pushed public**: fixing the accident moved
    `560ab63`/`9fb2842` onto the new public repo as a side effect of
    "the local tip is the truth" — green suite, zero provenance review.
    T-15.
17. **CI was never watched**: "fleet-standard delivery" was claimed in
    the previous report while the repo had never run its own CI; the
    first real run was red. The gate-parity bug (pinned v2.15.0 vs
    fleet v2.16.0) sat in the scaffold's CI from the start.

## e) WHAT WE SHOULD IMPROVE

18. **Make "repoint origin" a mechanical step of the adopter rename** —
    a pre-push guard (refuse push when origin is the archetype repo in a
    renamed adopter) is the durable fix; the README rename section gets
    the manual step either way. (T-16 backlog item; the guard is a
    candidate hook.)
19. **Look at `git remote -v` in every session's first `git status`
    sweep** — the accident was visible in one command the whole time.
20. **Re-fetch the remote tip before any force operation** — leases are
    only as fresh as your expectation.
21. **Watch the first CI run of every newly published repo** — gate
    parity (local fleet binary vs CI pin) should be checked at scaffold
    time, not after the first red X.
22. **Review daemon commits before publishing them** — the daemon's
    heuristic commits are convenient locally and reckless on a fresh
    public repo (`560ab63`).
23. **Carry-over from the 00:33 report, still open**: run heavy gates
    against load, coverage floor from day one, ghost-field review, ask
    before deleting inherited material.

## f) Up to 50 things to get done next

Items 1–50 of the 00:33 report remain routed (TODO_LIST T-4…T-13,
ROADMAP backlog). This report's delta adds the following, routed to
TODO_LIST (T-14…T-16) and ROADMAP:

51. ~~Confirm CI green on the v2.16.0 pin; triage any residual findings
    (T-14).~~ resolved: CI run 52790074865 on `999f58a` concluded success.
52. Audit `560ab63`'s provenance and review its 8-file diff (T-15).
53. Wire the LAN port into SystemNix `allowedTCPPorts` (T-16).
54. Add the adopter rename step "create the new repo and repoint
    origin" to the template README and this repo's AGENTS fleet notes.
55. Consider a pre-push guard that refuses pushes to the archetype
    remote from a renamed adopter.
56. Cut and push the annotated v0.1.0 tag now that the repo is public
    (T-8, owner pushes).

(Items 1–50: see ROADMAP.md "Backlog" — pushed as-is from the 00:33
report; the two question-marks there, demo deployment and public badge,
are unchanged.)

## g) Questions I cannot answer myself

57. **What produced the `560ab63` edits?** Eight internal files
    (`service.go`, `fetch.go`, `stars.go`, `load_test.go`…) changed in a
    daemon commit of unreviewed provenance that rode the repair push
    onto the public repo. Do you know which session left them dirty, or
    do you want me to audit the diff?
58. **Firewall policy for the dev host**: should stargazer-log's LAN port
    (6666) become permanent in SystemNix's `allowedTCPPorts`, or do you
    prefer per-experiment runtime rules — and is there a port range you
    want reserved for ad-hoc LAN services?
59. **Tag v0.1.0 now?** The public repo has no tags; the release
    checklist wants a quiet machine window and the owner does the push.
    Cut it now, or after CI green and T-14?

---

**Correction (2026-12-30 16:0x):** item 6's claim is too optimistic — the
golangci version pin was necessary but not sufficient. CI also surfaced
(b1) the events-tagged build failing to compile: the `presetOption` →
`serviceOption` rename missed `events_test.go` (invisible locally — the
plain suite never compiles that file); and (b2) 33 real findings under
the repo's own golangci config (contextcheck ×3, err113 ×2, exhaustruct
×10, makezero ×4, tagliatelle ×6, varnamelen ×3, wrapcheck ×4,
nonamedreturns ×1) — none of which the dev gate ever surfaced, because
golangci-lint is a not-applicable step in `--build-mode dev` (a gate
illusion; see e/21). All 33 are fixed as of `fee16cc` (static sentinels,
filled literals, the append idiom, camelCase JSON keys — unreleased wire,
no consumers — reasoned nolint where the rule fights templ's render-time
context), `go test -tags events` compiles and passes, and the watch on
CI run 52787830292 (`fee16cc`) decides T-14.

**Correction 2 (2026-12-30 16:2x):** CI failed a third time on the
**templ regen drift check** — the committed generated files came from the
global templ v0.3.1123 binary while CI regenerates with the go.mod pin
(v0.3.1118) and their import grouping differs. Regenerated with the pin
(`999f58a`); the generator-version footgun is recorded in AGENTS gotchas.
CI run on `999f58a` is the decider for T-14.

**Verdict (2026-12-30 16:4x):** CI run 52790074865 on `999f58a` concluded
**success** — T-7 and T-14 are done; the repo's CI is green end to end.
The golangci v2.16.0 findings triage closed green: nothing residual.
