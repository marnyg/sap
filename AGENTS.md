## Repository

The sovereign-actor protocol and its runnable side — see `README.md`
for the layout. Extracted from talos-config on 2026-11-28 (its ADR-0052
supersedes the monorepo decision, ADR-0020); talos-config's hub is now
one consumer, requiring these modules by tag.

Read `docs/desired-state/{goals,invariants,domain-model}.md` before
touching `protocol/`: the protocol's invariants are deployment-
independent — no talos, fly, nebula or Kubernetes in them, and nothing
in this repo may import a consumer.

Dependency rule (ADR-0013): `protocol`, `iroh-*` and `actors` never
import `agent` (`github.com/marnyg/sap/agent`, the agent product). The
agent is an outside application that happens to live here: it builds
from sap's exported packages only — no `internal/`. `pre-push` refuses
`marnyg/sap/agent` in a non-agent `go.mod`.

## Hosting

`origin` is Forgejo (`git.gw.mesh.internal/mar/sap`, the source of
truth); github.com/marnyg/sap is its push mirror (sync on commit) and
what the Go module proxy and consumers' flakes read. Push to origin
only. Beads sync to origin's `refs/dolt/data` (`bd dolt push`).

## Git hooks

`git config core.hooksPath .githooks` once per clone. `pre-push` refuses
a push that moves a module's vendored inputs while its nix `vendorHash`
is stale (`SKIP_VENDOR_HASH=1` bypasses), and — always — one that breaks
the dependency rule above.

## Quality gates

- `go test ./...` under `protocol/`, `actors/` and `agent/` is C-free
  and does NOT run the iroh-tagged code. The tagged suites are nix
  builds: `nix build .#iroh-transport`, `nix build .#actors-bin` and
  `nix build .#agent-bin` (the latter two are also the only things that
  compile `actors/cmd/` and `agent/cmd/`). Run all three after touching
  `protocol/`, `iroh-go/`, `iroh-transport/` or `actors/` — `agent`
  replaces them all, so its vendorHash moves too; `agent-bin` alone
  after touching only `agent/`.
- `nix shell --inputs-from . nixpkgs#quint -c verification/quint/check.sh run`
  after touching a model or a law the protocol tests cite.

## Releasing

sap's four modules are tagged together at one commit:
`protocol/vX.Y.Z`, `iroh-go/vX.Y.Z`, `iroh-transport/vX.Y.Z`,
`actors/vX.Y.Z`. Inside this repo they `replace` each other by relative
path; the `require` lines name the version being released, which is
what a consumer resolves. Bump them before tagging.

`agent` tags `agent/vX.Y.Z` on its own cadence (ADR-0013). It keeps its
relative `replace` lines too, but its `require` lines name an already
tagged sap version: an agent change that needs an unreleased sap change
ships as two releases — tag sap, then bump agent's `require` and tag
agent.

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

<!-- BEGIN BEADS INTEGRATION v:1 profile:minimal hash:46cd31e7 -->
## Beads Issue Tracker

This project uses **bd (beads)** for issue tracking. Run `bd prime` to see full workflow context and commands.

### Quick Reference

```bash
bd ready              # Find available work
bd show <id>          # View issue details
bd update <id> --claim  # Claim work
bd close <id>         # Complete work
```

### Rules

- Use `bd` for ALL task tracking — do NOT use TodoWrite, TaskCreate, or markdown TODO lists
- Run `bd prime` for detailed command reference and session close protocol
- Use `bd remember` for persistent knowledge — do NOT use MEMORY.md files

**Architecture in one line:** issues live in a local Dolt DB; sync uses `refs/dolt/data` on your git remote; `.beads/issues.jsonl` is a passive export. See https://github.com/gastownhall/beads/blob/main/docs/core-concepts/sync-concepts.md for details and anti-patterns.

## Agent Context Profiles

The managed Beads block is task-tracking guidance, not permission to override repository, user, or orchestrator instructions.

- **Conservative (default)**: Use `bd` for task tracking. Do not run git commits, git pushes, or Dolt remote sync unless explicitly asked. At handoff, report changed files, validation, and suggested next commands.
- **Minimal**: Keep tool instruction files as pointers to `bd prime`; use the same conservative git policy unless active instructions say otherwise.
- **Team-maintainer**: Only when the repository explicitly opts in, agents may close beads, run quality gates, commit, and push as part of session close. A current "do not commit" or "do not push" instruction still wins.

## Session Completion

This protocol applies when ending a Beads implementation workflow. It is subordinate to explicit user, repository, and orchestrator instructions.

1. **File issues for remaining work** - Create beads for anything that needs follow-up
2. **Run quality gates** (if code changed) - Tests, linters, builds
3. **Update issue status** - Close finished work, update in-progress items
4. **Handle git/sync by active profile**:
   ```bash
   # Conservative/minimal/default: report status and proposed commands; wait for approval.
   git status

   # Team-maintainer opt-in only, unless current instructions forbid it:
   git pull --rebase
   bd dolt push
   git push
   git status
   ```
5. **Hand off** - Summarize changes, validation, issue status, and any blocked sync/commit/push step

**Critical rules:**
- Explicit user or orchestrator instructions override this Beads block.
- Do not commit or push without clear authority from the active profile or the current user request.
- If a required sync or push is blocked, stop and report the exact command and error.
<!-- END BEADS INTEGRATION -->

