# TODO List

> Short-term, actionable, bounded work. One row per task; done items leave
> for CHANGELOG.md, raw ideas go to ROADMAP.md.

| ID   | Task                                                                                                                                | Status |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------- | ------ |
| T-4  | Consider a systemd user unit for always-on operation (template ships `systemd/*.service` patterns)                                  | open   |
| T-5  | Per-stargazer view: "everyone who starred me, and what they starred" (one query over the census)                                    | open   |
| T-6  | Make the buildflow dev gate reliably green on the loaded host (throttle or quiet-window), record one clean full pass                | open   |
| T-8  | Cut the annotated v0.1.0 tag per the release checklist                                                                              | open   |
| T-9  | Raise the coverage floor: add a 75% gate, lift `views`/`api` (repo total 73.9% at db10740)                                          | open   |
| T-10 | Dashboard screenshot or 10-second GIF in the README                                                                                 | open   |
| T-11 | Decide GHCR image-push secrets and publish the first image                                                                          | open   |
| T-12 | Badge archived repositories distinctly in the rollup (`Archived` serialized but rendered nowhere)                                   | open   |
| T-13 | ADRs for this app's own decisions: census TTL, refresh budget, newest-100 cap                                                       | open   |
| T-15 | Audit 560ab63's provenance: the daemon commit's 8-file diff pushed public without review                                            | open   |
| T-16 | (repo: SystemNix) Wire the LAN port rule into SystemNix `allowedTCPPorts` (persistent `networking.firewall` change on the dev host) | open   |
| T-17 | Add golangci-lint, a `-tags events` build, and a templ regen drift check to the dev-mode gate                                       | open   |
| T-18 | Audit generator inventory (templ, govalid, sqlc) for global-binary vs go.mod-pin drift                                              | open   |
| T-19 | Confirm the dashboard renders on the Mac over LAN (user-side check)                                                                 | open   |
| T-21 | Push today's doc fixes and watch CI (the image-push.yml comment edit triggers a run)                                                | open   |
| T-22 | Run the stack-selection stack-drift-check script over STACK.md to prove its enforcement leg                                         | open   |
