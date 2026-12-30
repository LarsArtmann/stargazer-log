## Symptom

Every adopter inherits `.github/workflows/image-push.yml` whose header
reads (lines 1–6 at `62e2113`):

> # Publish the Nix-built OCI image to GHCR (TODO row 5).
>
> # 
>
> # Explicit by design: a version tag or a manual dispatch, never every push
>
> # to master. This is a template, and its placeholder image should not be
>
> # republished on each commit; adopters choose their own cadence (add
>
> # `branches: [master]` under `push` for a latest-on-master image).

"(TODO row 5)" points at this repo's TODO_LIST numbering, which adopters
replace wholesale; "This is a template, and its placeholder image should
not be republished" reads, in an adopter, as an instruction not to publish
their real image. Stargazer-log rewrote its copy on 2026-12-30.

## Fix

- [ ] Reword the header to state the policy without the self-reference:
      explicit cadence by design (a `v*` tag or a manual dispatch, never every
      push), with the `branches: [master]` hint for a latest-on-master image.

## To verify

`grep -n "template\|TODO row" .github/workflows/image-push.yml` returns
nothing and the cadence policy still reads complete.

💘 Generated with Crush
