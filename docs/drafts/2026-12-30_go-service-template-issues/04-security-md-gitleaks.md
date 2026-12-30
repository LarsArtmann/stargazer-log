## Symptom

SECURITY.md at `62e2113` (lines 44–45):

> No secret is committed; `.gitignore` carries the fleet's secret patterns
> (`*.pem`, `*.key`, `.env*`). A CI secret scanner is planned, not present —
> tracked in `TODO_LIST.md` row 12 rather than claimed here.

Meanwhile `.github/workflows/ci.yml` at the same commit (lines 73–79)
installs gitleaks v8.30.1 pinned and runs `gitleaks git . -v --redact` on
every push. The policy underclaims a control that exists and ships, and
every adopter inherits the contradiction — stargazer-log did until its
2026-12-30 docs audit.

## Fix

- [ ] Reword the bullet to name the existing scan: `gitleaks git . -v
  --redact` in `ci.yml` (and the local gate that runs the same scan).
- [ ] Close TODO_LIST row 12 as done-by-CI if it still tracks the scanner.

## To verify

`grep -n "planned, not present" SECURITY.md` returns nothing; the policy
names the gitleaks job it is claiming credit for.

💘 Generated with Crush
