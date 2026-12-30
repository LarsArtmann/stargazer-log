## Symptom

Stargazer-log — a renamed adopter scaffolded 2026-12-28 — ran `git sync`
with `origin` still pointing at this repo: 100+ adopter commits
fast-forwarded onto this master, public, scanned by Dependabot within the
hour. Repaired 2026-12-30 by an approved force-push (master back at
`62e2113`, verified via the API). The full incident record is public:
[LarsArtmann/stargazer-log `docs/status/2026-12-30_15-45_publish-repaired-lan-taught.md`](https://github.com/LarsArtmann/stargazer-log/blob/master/docs/status/2026-12-30_15-45_publish-repaired-lan-taught.md)
and the fleet note in its
[AGENTS.md](https://github.com/LarsArtmann/stargazer-log/blob/master/AGENTS.md).

## Root cause (source)

The README's rename flow — "Then rename (the only mechanical step)", steps
1–7 at `62e2113` — covers module path, names, `pname`, command, brand,
tidy + format, and the grep proofs. It never creates the adopter's own
repo and never repoints `origin`: `grep -n "origin\|git remote\|gh repo"
README.md` at `62e2113` returns nothing. The framing ("the only mechanical
step") invites running the sync right after the rename, and `git sync`
then does the worst possible thing: pushes the renamed tree onto this
repo's master as a fast-forward.

## Fix

- [ ] README "Start": add the mechanical step before any sync —
      `gh repo create <name> --public` (or private), then
      `git remote set-url origin git@github.com:<owner>/<name>.git`.
- [ ] Durable guard worth considering: a pre-push check that refuses a
      push when `origin` still names the archetype repo in a renamed adopter.

## To verify

Walk the flow in a fresh clone: after the rename section, `git remote -v`
names the new repo, so the first `git sync` cannot reach this master.

💘 Generated with Crush
