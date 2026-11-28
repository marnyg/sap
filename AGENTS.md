## Repository

The sovereign-actor protocol and its runnable side — see `README.md`
for the layout. Extracted from talos-config on 2026-11-28 (its ADR-0052
supersedes the monorepo decision, ADR-0020); talos-config's hub is now
one consumer, requiring these modules by tag.

Read `docs/desired-state/{goals,invariants,domain-model}.md` before
touching `protocol/`: the protocol's invariants are deployment-
independent — no talos, fly, nebula or Kubernetes in them, and nothing
in this repo may import a consumer.

## Git hooks

`git config core.hooksPath .githooks` once per clone. `pre-push` refuses
a push that moves a module's vendored inputs while its nix `vendorHash`
is stale (`SKIP_VENDOR_HASH=1` bypasses).

## Quality gates

- `go test ./...` under `protocol/` and `actors/` is C-free and does
  NOT run the iroh-tagged code. The tagged suites are nix builds:
  `nix build .#iroh-transport` and `nix build .#actors-bin` (the latter
  is also the only thing that compiles `actors/cmd/`). Run both after
  touching `protocol/`, `iroh-go/`, `iroh-transport/` or `actors/`.
- `nix shell --inputs-from . nixpkgs#quint -c verification/quint/check.sh run`
  after touching a model or a law the protocol tests cite.

## Releasing

All four modules are tagged together at one commit:
`protocol/vX.Y.Z`, `iroh-go/vX.Y.Z`, `iroh-transport/vX.Y.Z`,
`actors/vX.Y.Z`. Inside this repo they `replace` each other by relative
path; the `require` lines name the version being released, which is
what a consumer resolves. Bump them before tagging.

<!-- docs-skill:start -->
## Documentation contract

This repo uses a structured docs layout (see `docs/README.md`). Follow these rules in every session:

1. **At session start**, read the closest `docs/desired-state/` to the work you're about to do:
   - Always read repo-root `docs/desired-state/{goals,invariants,domain-model}.md`.
   - If you're working under a sub-scope with its own `docs/desired-state/` (e.g. `services/X/docs/desired-state/`), read that too.
   - Follow links from parent `docs/README.md` into sub-scopes whose code you'll touch. Skip the rest.

2. **Also read** `docs/day-to-day/handoff.md` and `docs/day-to-day/focus.md` at session start to pick up cross-session context.

3. **Invariants are hard constraints.** If a change would violate one in any `desired-state/invariants.md`, stop and escalate to the user — do not silently resolve. Either the invariant is wrong (update it) or the change is wrong (revisit).

4. **At the end of meaningful work** (feature done, milestone hit, before PR, or when the user signals end-of-session), invoke `/skill:docs-update` to refresh `day-to-day/` files and prompt for ADRs.

5. **Budget:** keep each scope's `goals.md` + `invariants.md` under ~300 lines total; `domain-model.md` is exempt — as expressive as the domain requires, and it may split into `domain-model/<area>.md` files (root file = summary + diagram + glossary + links; follow links only into areas your work touches). Traverse at most ~3 scopes deep per session. If you're hitting the budget, propose pruning.
<!-- docs-skill:end -->
