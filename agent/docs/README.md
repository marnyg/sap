# Agent Documentation (sub-scope)

Structured docs for **the agent product** — the LLM coding agent built
on the sovereign-actor protocol (`github.com/marnyg/sap/agent`, the
code beside this folder). It is an **outside application** that
happens to live in this repo (ADR-0013 in the protocol scope): it
builds from sap's exported packages and the written protocol only, and
nothing in the protocol's docs may depend on it. This is a *sub-scope*
of the repo-root [`docs/`](../../docs/README.md) tree and mirrors its
layout:

- **`desired-state/`** — the product's OWN
  [goals](desired-state/goals.md),
  [invariants](desired-state/invariants.md) and
  [domain model](desired-state/domain-model.md) (Agent backend,
  Session, Workspace, Uploader, Project, Goal, Flow, Persona, Task).
  Protocol terms (Facet, Chain-on-connect, Spawn, Lease, …) are
  **linked, never copied**, to the protocol's
  [domain model](../../docs/desired-state/domain-model.md).
- **`technical/adrs/`** — decisions scoped to the product. Agent ADRs
  start at **0001** in this scope ([index](technical/adrs/README.md)).
  The product's earlier decisions were made in talos-config (one of its
  consumers) and are linked from ADR-0001 as history, not copied.

There is no `day-to-day/` here yet; until this scope accrues its own
sessions, cross-session context stays in the repo root's
[`day-to-day/`](../../docs/day-to-day/handoff.md).

## History

Until 2026-11-29 the product's model lived in talos-config's root
glossary and its decisions in talos ADR-0035/0036/0037/0043; the
Uploader lived in the protocol's domain model. ADR-0013 (protocol
scope) moved the code into its own module, and
[ADR-0001](technical/adrs/0001-the-agent-product-design-lives-here.md)
makes this scope the product's design home. talos-config keeps what is
its own deployment (Sandbox, Agent run) and points here.

## Traversal (from `AGENTS.md`)

When working under `agent/`, read repo-root
`docs/desired-state/{goals,invariants,domain-model}.md` (the protocol
the product stands on) **and** this scope's `desired-state/` files, in
that order: invariants first — they are hard constraints — then goals,
then the domain model. Traverse at most ~3 scopes deep per session.
Budget: this scope's `goals.md` + `invariants.md` stay under ~300
lines total; `domain-model.md` is exempt.
