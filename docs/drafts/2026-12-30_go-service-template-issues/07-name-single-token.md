## Symptom

Stargazer-log's first rename attempt set `Name` to "Stargazer Log". The
cmdguard CLI root became "Stargazer", and the pinned unknown-verb test
failed ("Stargazer serve" instead of "stargazer-log serve"). The fix was
keeping `Name` single-token; the constraint and the evidence are public in
the adopter's
[AGENTS.md gotcha](https://github.com/LarsArtmann/stargazer-log/blob/master/AGENTS.md)
and its
[first status report](https://github.com/LarsArtmann/stargazer-log/blob/master/docs/status/2026-12-30_00-33_stargazer-log-first-gate-green.md).

## Root cause (source)

README "Start" step 2 at `62e2113` (line 32) renames the `internal/app`
`Name`/`Short` consts with no shape constraint, and the shipped value —
`internal/app/service.go` line 22, `Name = "app"` — gives no hint that the
token shape matters. cmdguard derives the CLI root command from `Name`'s
first word, so a multi-word `Name` renames the wrong surface: display
uses it verbatim, the CLI root takes the first word, and the pinned
unknown-verb test fails only later, after the rename feels done.

## Fix

- [ ] Step 2: add the constraint — keep `Name` a single token (it feeds
      the CLI root verb and the brand generator's initial); name what a
      multi-word `Name` breaks.

## To verify

Walk the flow in a fresh clone with `Name = "Stargazer Log"`: the doc
warns up front, or the unknown-verb test fails as a rename-flow step
rather than a surprise after it.

💘 Generated with Crush
