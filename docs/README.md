# Protocol Documentation (repo root scope)

Structured docs for the **sovereign-actor protocol** — the reusable
core this repo is built around (decision `talos-config-5w1`). Since the
extraction (2026-11-28, talos-config ADR-0052) this is the repo's
**root scope**; the agent product is a sub-scope below it
(`agent/docs/`). Layout:

- **`desired-state/`** — the protocol's OWN goals, invariants, and
  domain model. Written independently of talos, fly, nebula, or
  Kubernetes: nothing here may name a specific deployment. The north
  star an agent reads before touching `protocol/` code.
- **`spec/`** — the protocol's **normative definition** (invariant
  14): wire formats, verification rules, mandated facets, transport
  bindings, with conformance vectors in `protocol/testdata/vectors/`.
  States *what*; the why stays in `desired-state/` and the ADRs.
- **`technical/adrs/`** — decisions scoped to the protocol itself.
  Protocol ADRs start at **0001** in this scope. The protocol's
  *founding* decisions are root ADRs **0017** (authority as
  caller-carried delegation certs), **0018** (unseal = `speak-as` to a
  hot key), and **0019** (time as a trust input / `iat` low-water
  mark); they are **referenced, not copied**.
- **`day-to-day/`** — active cross-session context (handoff, focus,
  notes, exploration log) for the whole repo.
- [`sovereign-actor-protocol.md`](sovereign-actor-protocol.md) — the
  original design sketch (v4). Authoritative narrative; being
  gradually absorbed into `desired-state/`.

## Sub-scopes

- [`agent/docs/`](../agent/docs/README.md) — **the agent product**,
  an outside application on the protocol (ADR-0013): its own goals,
  invariants, domain model (Agent backend, Session, Workspace,
  Uploader, Project, Goal, Flow, Persona, Task) and ADRs from 0001.
  Nothing in this scope may depend on it.

## Relation to talos-config

_(Since 2026-11-28 this is its own repo — talos-config ADR-0052. A path
written `talos-config:docs/…` is in
[github.com/marnyg/talos-config](https://github.com/marnyg/talos-config).)_

talos-config's root (`talos-config:docs/`) documents the **talos deployment** — the
protocol's *first consumer*. Where the two scopes share a term
(Actor, Sovereign, Delegate, Verb, Grant, Consent grant, Facet,
Attenuation, Speak-as, Time / low-water mark, Authorize, Projection),
the **root glossary**
([`talos-config:docs/desired-state/domain-model.md`](https://github.com/marnyg/talos-config/blob/main/docs/desired-state/domain-model.md))
is authoritative for the deployment; this scope copies the definition
verbatim and cites it, and must never contradict it. The direction of
generality is the difference: the root scope is the N=1 single-sovereign
instance; this scope is the N-sovereign, deployment-free protocol.

## Traversal (from `AGENTS.md`)

When working under `protocol/`, read repo-root
`docs/desired-state/{goals,invariants,domain-model}.md` **and** this
scope's `desired-state/` files. Traverse at most ~3 scopes deep per
session. Budget: this scope's `goals.md` + `invariants.md` stay under
~300 lines total; `domain-model.md` is exempt.
