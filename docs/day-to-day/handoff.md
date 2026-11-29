# Handoff — sovereign-actor protocol

<!-- "Where we left off" for the protocol scope. Overwritten per session.
     Deployment (talos/hub/fly) context lives in the root handoff. -->

## Last session

2026-11-29 — the agent product split, designed and built (ADR-0013).

- Morning: gates green on the extracted tree; `sap-7vu` fixed
  (`46c20ea`: `#task` dials agent-events before the ack; atomic
  `SetRun`); grill-design on the split → ADR-0013 Proposed, invariant
  14 (the protocol is its written definition), goal *An open protocol*.
- Afternoon: a herdr swarm (pi, opus-5.5, one fresh worker per bead)
  landed ADR-0013 steps 1–4 plus two debt chores, each re-verified on
  main before merge (reports in `/tmp/swarm/*.md`):
  - `sap-5m0` (`41acccb`): chain-on-connect bundle + `AdmitStream` with
    pins in `protocol/actor`; `parent.Admit`/`cmd/spawn` call it.
  - `sap-b8f` (`c6dcee6`): split test asserts the split's own record.
  - `sap-7kr` (`c7cc272`): `child.Options.OnGrants`; the agent is a
    caller-wired add-on (`NewAgent`).
  - `sap-70q` (`f5eb311`): rejected agent-events requests close the
    connection, so the 403 reaches the child.
  - `sap-nm5` (`04b885c`): module `github.com/marnyg/sap/agent`; public
    `actors/boot`; generic `cmd/child` + `cmd/spawn`; images
    `sap-actors` / `agent-child` / `agent-parent`; pre-push dependency
    rule; AGENTS.md release cadence.
  - `sap-nf7` (`b27992a`): `agent/docs` scope (invariant 1, product
    model moved in from talos-config and the protocol model).

## Loose threads

- **Nothing pushed, no tags, beads not closed** — awaiting the owner.
  Tags when ready: sap's four lockstep (protocol, iroh-go,
  iroh-transport, actors — `require` lines first), then `agent/v0.1.0`.
- ADR-0013 says "Accepted when step 3 lands" — it has; status not
  flipped yet. Exploration-log "Product split" prunes once it is.
- talos side: `talos-config-oke7` (image refs, batch/tmux modes,
  `agent-spawn` rename, docs pointer) — see notes.md interim entry.
- Open calls from the workers: cmd/spawn's loop copied, not extracted
  (~190 lines duplicated in `agent/cmd/agent-spawn`/`child`); package
  `child` in agent with sap's aliased `sapchild`; hideProc dropped from
  the generic child; Transition/Attempt terms still in talos-config.
- Wire spec + vectors (`sap-m80`); invariant 14 stated, not met.

## Suggested next steps

- Push, tag, close the six beads; then `talos-config-oke7`.
- `sap-i14` is unblocked (the parent as issue processor) — in
  `agent/docs` scope now.
