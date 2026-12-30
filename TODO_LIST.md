# TODO List

> Short-term, actionable, bounded work. One row per task; done items leave
> for CHANGELOG.md, raw ideas go to ROADMAP.md.

| ID   | Task                                                                                                                 | Status |
| ---- | -------------------------------------------------------------------------------------------------------------------- | ------ |
| T-4  | Consider a systemd user unit for always-on operation (template ships `systemd/*.service` patterns)                   | open   |
| T-5  | Per-stargazer view: "everyone who starred me, and what they starred" (one query over the census)                     | open   |
| T-6  | Make the buildflow dev gate reliably green on the loaded host (throttle or quiet-window), record one clean full pass | open   |
| T-7  | Prove GitHub Actions green on the pushed repo (rename-proof of `.github/workflows`)                                  | open   |
| T-8  | Cut the annotated v0.1.0 tag per the release checklist                                                               | open   |
| T-9  | Raise the coverage floor: add a 75% gate, lift `views`/`api` (repo total 73.9% at db10740)                           | open   |
| T-10 | Dashboard screenshot or 10-second GIF in the README                                                                  | open   |
| T-11 | Decide GHCR image-push secrets and publish the first image                                                           | open   |
| T-12 | Badge archived repositories distinctly in the rollup (`Archived` serialized but rendered nowhere)                    | open   |
| T-13 | ADRs for this app's own decisions: census TTL, refresh budget, newest-100 cap                                        | open   |
| T-14 | Confirm CI green on the golangci v2.16.0 pin; triage any residual findings under the older pin                       | open   |
| T-15 | Audit 560ab63's provenance: the daemon commit's 8-file diff pushed public without review                             | open   |
| T-16 | Wire the LAN port rule into SystemNix `allowedTCPPorts` (persistent `networking.firewall` change)                    | open   |
