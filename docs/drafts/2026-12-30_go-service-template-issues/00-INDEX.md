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
| 7 | 07-name-single-token.md          | Rename flow lets a multi-word Name through — cmdguard derives the CLI root from Name first word and the pinned unknown-verb test breaks  | FILED: go-service-template#16 |

Issues 1–6 filed 2026-12-30 17:49 UTC, #16 filed 18:0x UTC — all against
master `62e2113`; check-draft 0 FAIL / 0 WARN on every body.
Considered and NOT filed: the templ global-binary-vs-go.mod-pin footgun
(BuildFlow-owned — its templ-generate runs `go tool templ` per BuildFlow's
own docs, and the CLI-skew problem is already tracked in BuildFlow's own
drafts); `APP_ADDR`/firewall behavior (appkit + host config, not the
template). Known gap: #11's evidence link (the 18-34 report) 404s until
today's last local batch (MIT LICENSE, the 18-34 report, the T-21/T-22
rows, these drafts) is pushed — remote master `b5b4682` already carries
every other linked file.
