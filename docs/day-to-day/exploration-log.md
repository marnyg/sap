# Exploration Log — sovereign-actor protocol

<!-- "What we've tried and ruled out." Prevents re-attempting dead ends across sessions.
     Granularity: strategy-level pivots only. Protocol scope only; the
     talos deployment's log is talos-config:docs/day-to-day/exploration-log.md. -->

<!-- 2026-09-13: §M2 (nine ruled-out alternatives, grill-design
     2026-09-12) pruned — ADR-0001 is Accepted and built (0bc.2.1–.6).
     The rulings live in technical/adrs/0001-*.md and the glossary
     (Envelope, Invocation, Reply, Location record, Renewal beat,
     Facet, Transport, Mailbox). Recover from git history if needed. -->

<!-- 2026-09-29: §M4 (birth handshake, provider seam, extend trigger,
     acceptance shape; grill-design 2026-09-21) pruned — ADR-0008 and
     ADR-0009 are Accepted after the live run (0bc.4.6), and every
     ruled-out alternative is in their Considered Options. Recover from
     git history if needed. -->

<!-- 2026-10-19: §Root rotation (spike aja2, 2026-10-13 → 2026-10-18)
     pruned — ADR-0010 and ADR-0011 are Accepted (d0o0 closed, pins
     from talos/pins/ live on hub 3267876). The rulings — chain vs pin
     as the anchor, rooted equivocation (the rotation.qnt FINDING),
     the subtractive pin hop (authorize.qnt mutant p1), `res` pinned
     (djdl) — live in their Decision Outcome / Consequences. Recover
     from git history if needed. -->

<!-- 2026-11-28: §Relay admission (spike qx5c, same day) pruned —
     ADR-0012 is Accepted. Both dead ends — the chain as iroh's relay
     bearer token (not replaceable on a live endpoint; pinned in
     irohtransport.Options.RelayToken's comment) and the parent
     vouching for the child's key — are in its Considered Options.
     Recover from git history if needed. -->

## Product split (spike sap-y7y, grill-design 2026-11-29)

The agent product leaves the generic child through one seam. Ruled out:

- **An `Extension` interface on the child** (`Install`, `OnBorn`,
  `OnRenew`, `Shutdown`). Three methods more than the coupling needs:
  `Options.Serves` already carries the extra facets (their handlers are
  the caller's to install), and shutdown is the caller's once `Run`
  returns — the agent's `defer ag.shutdown()` runs at that same moment.
  A framework for N=1.
- **Inverted control** (the child exports Born + beat as steps, the
  add-on writes its own loop). Every add-on would re-implement lapse
  and relay presentation — the generic part the split exists to keep
  in one place.

Pinned instead: `Options.OnGrants(copy of a.Grants, parent hints)`,
on Run's goroutine, after Born (before the relay presentation — the
2026-11-28 ordering) and after each successful renewal.

Chain-on-connect's bundle and rule move to `protocol/actor`
(`EncodePreamble`/`DecodePreamble`, `(*Actor).AdmitStream` with pins
and `Observe`). Ruled out:

- **A generic `actors/` package** (`streamadmit`). The domain model
  already defines chain-on-connect as protocol, and the rule needs the
  actor's state (`Authority`, `Pins`, `Observe`); outside the actor
  every caller re-assembles it — which is how both copies
  (`parent.Admit`, `cmd/spawn`) dropped `Pins` and judge a pinned
  identity by pre-ADR-0011 resolution.
- **`protocol/facethttp`.** Wrong layer: admission is transport- and
  HTTP-independent; facethttp starts after it.

`cmd/spawn` splits on the same line: sap keeps the protocol instrument
(spawn, `#ping`, `#renew → #extend` rounds, lapse, lighthouse lookup);
the agent half (`-prompt/-repo/-ref/-title/-session-dir`, the sink, the
agent-events outfit, `task()`) becomes the product's direct-session
binary, flags kept (talos ADR-0043's `spawn -prompt` path survives with
a binary rename). Ruled out:

- **All of `cmd/spawn` to the product.** sap loses the reference parent
  its acceptance runs and ADR-0008/0009 are written against.
- **Retiring the direct path** (everything through the parent).
  Overturns talos ADR-0043's "survives unchanged" — a consumer's call.
- **A plugin hook in `cmd/spawn`.** A framework for one caller.
- **Folding the direct session into `cmd/sap`.** `cmd/sap` is a C-free
  HTTP client of the parent; iroh would make it cgo.

Layout: module `github.com/marnyg/sap/agent` (what it is, not a brand —
the brand from sap-i14 renames the path only at the own-repo move);
generic `cmd/child` in sap, `agent/cmd/child` with today's env
contract; images `sap-actors` (child, provisioner, lighthouse),
`agent-child` (pi + agent child), `agent-parent`; the batch/tmux modes
to talos-config; `agent/vX.Y.Z` tags on its own cadence, sap's four
stay lockstep; one flake; pre-push refuses `marnyg/sap/agent` in a
non-agent go.mod. Ruled out:

- **A brand name now** — pre-empts sap-i14; risks a second rename.
  **`product/`/`app/`** — says nothing; ambiguous at the second app.
- **Packages inside the `actors` module** — keeps the four-tag
  lockstep and leaves the one-way dependency unenforced.
- **The `SAP_PI` switch kept in the generic `cmd/child`** — `actors`
  would import `agent`.
- **One agent image for child + parent** — every parent rollout pulls
  pi's ~450 MB closure.
- **The talos batch/tmux modes in `agent-child`** — one deployment's
  layout inside the product's image.
- **Five-way lockstep**; **commit-only versioning** (Go consumers need
  tags); **a separate flake** (second input for talos-config; wait for
  the own-repo move).

Docs: `agent/docs/` sub-scope (same layout, ADRs from 0001), moved in
the same change set as the code. In: the Uploader (from this model;
line ~294 keeps a product-free example), and from talos-config Parent
(renamed — "parent" is a protocol role here), Session, Workspace,
Project, Goal, Flow, Persona, Task; talos keeps Sandbox, Agent run and
a pointer. talos ADR-0037/0043 stay as history, linked from the agent
scope's ADR-0001. The dependency rule lives in AGENTS.md + ADR-0013 +
pre-push. Ruled out:

- **Product docs left in talos-config** — the product documented by
  one of its consumers.
- **One scope with an "Applications" section** — product terms back in
  the protocol model invariant 14 just separated.
- **Copying the ADRs** — two copies drift.
- **The dependency rule as a protocol invariant** — repo layout is not
  a property of the protocol; **hook-only, unwritten** — a refusal
  with no stated reason.
