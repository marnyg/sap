# Goals — the agent product

<!-- The product's OWN higher-order outcomes. The protocol's goals live
     in ../../../docs/desired-state/goals.md; a deployment's (talos)
     in its own repo. Framing source: spike `sap-i14` (names the
     product), migrated from talos-config-y8m0 at the extraction. -->

## What the product is

An LLM coding agent run as sovereign actors: an **agent backend**
rents a sandboxed child per session over the protocol, the child runs
the coding agent on one repo and streams the run back, and the result
is a branch and a pull request. Its terms are in the
[domain model](domain-model.md).

## Current goals

- **Tasks above sessions.** The unit a person works with is a
  **task** — a piece of work with a why — not a session. Sessions are
  attempts a task spends; a crashed or lost session leaves the task
  where it was and counts a retry, never loses the work's place.
  _(sap-i14; talos ADR-0043.)_
- **Flows of persona-driven states.** A task moves through an
  immutable, versioned **flow** whose states are each driven by a
  person, by an agent run under a **persona**, or by the task's
  children ending. A transition is one backend-owned operation,
  checked against the state's exits; auto-progress when all children
  end is the only orchestration primitive. _(sap-i14; ADR-0043.)_
- **Project goals as the frame.** Every task names a **goal** of its
  **project** and says why; a worker reads that frame first. Flows,
  personas and goals live in the product's store, not in any repo.
  _(sap-i14.)_
- **The product is the only front door.** Work enters through the
  product's API and UIs — no GitHub/Forgejo issue import.
  _(sap-i14, decided.)_
- **Built the way a stranger would build it.** The first application
  on the protocol is the proof that one can be built from sap's public
  seams alone (invariant 1; protocol ADR-0013; the open-market
  direction, `sap-5z5`).
