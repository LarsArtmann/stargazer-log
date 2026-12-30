# Security Policy

## Supported Versions

| Version        | Supported  |
| -------------- | ---------- |
| Latest release | ✅ Current |

Only the latest release receives security fixes. Please update to the latest
version before reporting issues found in older releases.

## Reporting a Vulnerability

Please do **not** open public issues for security problems. Report privately instead:

- **GitHub Security Advisory**: https://github.com/LarsArtmann/stargazer-log/security/advisories/new

### What to include

- Vulnerability type and severity
- Steps to reproduce
- Potential impact
- Proof of concept (if available)

### Response commitments

| Phase            | Timeline                    |
| ---------------- | --------------------------- |
| Initial response | Within 48 hours             |
| Triage           | Within 72 hours             |
| Disclosure       | Coordinated, within 90 days |

## Security Practices

- Every change passes the owner's gate (`buildflow --build-mode dev`: build,
  race tests, Nix build, formatter, docs gates) and CI (build/vet/test, the
  events-tagged build, golangci-lint at the fleet pin, the templ regen
  drift check). This is a solo-owner project — there is no external review
  step, and the policy says so rather than implying one.
- Dependency updates ride Dependabot (gomod + GitHub Actions), except
  `templ` and the `go-appkit` modules: those move by hand
  through the stamp ritual (regenerate views, recompute `vendorHash`, keep
  the preset tuple together). Nix flake inputs ride the appkit train ritual.
- No secret is committed; `.gitignore` carries the fleet's secret patterns
  (`*.pem`, `*.key`, `.env*`). CI runs `gitleaks git . -v --redact` over the
  history on every push (`ci.yml`), and the local gate runs the same scan
  (`scripts/docs-command-smoke.sh`).

---

_Maintained with [securitymd](https://github.com/LarsArtmann/securitymd). Last updated: 2026-12-30._
