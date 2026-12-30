## Symptom

Stargazer-log (public since 2026-12-30) shipped both files with this
repo's identity until its docs audit caught it:

- `CONTRIBUTING.md` titled "Contributing to go-service-template", pointing
  contributors at the archetype's doctrine, with the image repo hard-coded
  as `ghcr.io/larsartmann/app` (the flake's actual output is
  `container.registry/<pname>` = `ghcr.io/larsartmann/stargazer-log`),
  and referencing "the stamp block in AGENTS.md" — which adopters' AGENTS.md
  does not carry.
- `SECURITY.md` pointing at
  `https://github.com/LarsArtmann/go-service-template/security/advisories/new`:
  a vulnerability report for the adopter lands in the archetype's inbox.

## Root cause (source)

The rename flow at `62e2113` (README "Start", steps 1–7) renames module
path, names, `pname`, command, and brand. Neither CONTRIBUTING.md
(lines 1, 33, 127, 132) nor SECURITY.md (line 16) is mentioned anywhere in
the flow, and the "What's inside" table lists both files without rename
notes. A related ripple: step 7 says "delete `scripts/adopter-smoke.sh`
once renamed", but the smoke's classified row for it
(`scripts/docs-command-smoke.sh` line 164) and the doc mentions that
satisfy it outlive the deletion, so the inventory documents a command the
flow just told the adopter to remove.

## Fix

- [ ] Add a rename step (or extend the docs step): rewrite CONTRIBUTING.md
      identity + image repo and the SECURITY.md advisory URL to the adopter
      repo.
- [ ] Make step 7's deletion complete: name the smoke classified row and
      the doc mentions that must go with the script.

## To verify

Fresh adopter after the flow: `grep -rn "go-service-template"` outside
deliberate archetype references returns nothing, and SECURITY.md's
advisory URL resolves to the adopter's own advisories page.

💘 Generated with Crush
