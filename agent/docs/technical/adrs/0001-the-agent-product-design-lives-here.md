# ADR-0001: The agent product's design lives in `agent/docs`

- Status: Accepted 2026-11-29.
- Date: 2026-11-29
- Related: protocol-scope [ADR-0013](../../../../docs/technical/adrs/0013-the-agent-product-is-an-outside-application-module.md)
  (the agent is an outside application in its own module; its "Docs"
  decision is the one this ADR carries out), bead `sap-nf7`
  (ADR-0013 step 4), `sap-i14` (names the product; may rename the
  Agent backend), talos-config `talos-config-oke7` (talos's pointer
  to this scope).
- History (talos-config ADRs, superseded as the design home by this
  one, kept as the record of how the product was decided):
  - [talos ADR-0035](https://github.com/marnyg/talos-config/blob/main/docs/technical/adrs/0035-kata-containers-is-the-sandbox-layer-for-agent-workloads.md)
    — Kata Containers is the sandbox layer for agent workloads.
  - [talos ADR-0036](https://github.com/marnyg/talos-config/blob/main/docs/technical/adrs/0036-the-first-agent-is-a-plain-job-with-pi-entered-through-the-kubeconfig.md)
    — the first agent is a plain Job with pi, entered through the
    kubeconfig.
  - [talos ADR-0037](https://github.com/marnyg/talos-config/blob/main/docs/technical/adrs/0037-the-parent-actor-is-the-agent-backend.md)
    — the parent actor is the agent backend: sessions in its own
    store, pi driven over RPC, results as Forgejo branches.
  - [talos ADR-0043](https://github.com/marnyg/talos-config/blob/main/docs/technical/adrs/0043-the-parent-is-an-issue-processor-tasks-on-flows-of-persona-driven-states.md)
    — the parent is an issue processor: tasks on flows of
    persona-driven states.

## Context and Problem Statement

The agent's code left the `actors` module for its own module
`github.com/marnyg/sap/agent` (protocol ADR-0013, step 3). Its design
did not: the product's model (Parent, Session, Workspace, Project,
Goal, Flow, Persona, Task) lived in talos-config's root glossary — the
glossary of one of its consumers — its decisions in talos ADRs, and
its Uploader in the protocol's own domain model, where invariant 14
says an application's formats do not belong.

## Decision Outcome

**From 2026-11-29 the agent product's design lives in `agent/docs/`**,
a sub-scope with the repo's layout (`desired-state/`,
`technical/adrs/` numbered from 0001):

- [Invariant 1](../../desired-state/invariants.md): the agent is an
  outside application (confirmed by the owner 2026-11-29).
- The [domain model](../../desired-state/domain-model.md) takes the
  Uploader from the protocol's model (whose Facet entry keeps a
  product-free example) and, from talos-config, Parent — renamed
  **Agent backend**, since "parent" is a protocol role here — Session,
  Workspace, Project, Goal, Flow, Persona and Task. Protocol terms are
  linked, not copied.
- The talos ADRs above stay where they are, as history. A new product
  decision is an ADR in this scope; one that changes the protocol is a
  protocol-scope ADR under the ADR-0005 pattern (invariant 1).
- talos-config keeps Sandbox and Agent run (its deployment of the
  product) and points here (`talos-config-oke7`).

### Consequences

- Good: the product's design moves with its code and its tags; the
  protocol's model reads without the product; a consumer no longer
  holds the product's definitions.
- Bad: for a while the product's history is split across two repos —
  the talos ADRs, and the Transition/Attempt entries not yet moved,
  are read there.
- Neutral: "Agent backend" is a working term; `sap-i14` names the
  product and may rename it.
