# go-service-template issue drafts — 2026-12-30 (docs-health audit of stargazer-log)

All premises verified against master `62e21136e2777981ad1931ad1fb893c83e378100`
(clone at `~/.cache/go-service-template-filing/`). Solicited filing (Lars
asked): no provenance banner, Crush footer on bodies. One issue per
actionable unit.

| # | File                             | Title                                                                                                                                    | Status                        |
| - | -------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------- |
| 1 | 01-rename-flow-origin.md         | Rename flow never says "create the adopter repo and repoint origin" — `git sync` fast-forwarded an adopter onto this master              | FILED: go-service-template#10 |
| 2 | 02-smoke-selftest-halves.md      | docs-command-smoke `--self-test` checks a different contract than the full run — three undocumented commands passed every gate for a day | FILED: go-service-template#11 |
| 3 | 03-rename-flow-identity-docs.md  | Rename flow ships CONTRIBUTING.md and SECURITY.md with the template's identity — SECURITY.md misroutes vulnerability reports             | FILED: go-service-template#12 |
| 4 | 04-security-md-gitleaks.md       | SECURITY.md calls the CI secret scanner "planned, not present"; ci.yml has run gitleaks all along                                        | FILED: go-service-template#13 |
| 5 | 05-contributing-dev-gate-lint.md | CONTRIBUTING claims `--build-mode dev` wraps golangci-lint — it never runs there; findings surfaced only in CI                           | FILED: go-service-template#14 |
| 6 | 06-image-push-header.md          | image-push.yml header speaks as the template and cites "TODO row 5" — both rot in every adopter                                          | FILED: go-service-template#15 |

All six filed 2026-12-30 17:49 UTC against master `62e2113`; check-draft
0 FAIL / 0 WARN on every body.
