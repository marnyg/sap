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

- **Released 2026-11-29** at `65deed4`: protocol/iroh-go/iroh-transport/
  actors `v0.1.1`, `agent/v0.1.0`; ADR-0013 Accepted; the six swarm
  beads closed; build calls recorded as decision `sap-8mk`.
- Broken windows fixed after the swarm (`3a1bbb5`): store failures are
  500s not 403s on agent-events, fixed refuse reasons in
  agent/cmd/parent, `ORDER BY created, rowid`, root docs README.
- talos side: `talos-config-oke7` (image refs — the parent left
  `sap-actors`; batch/tmux modes; `agent-spawn` rename; docs pointer).
  Until then see notes.md's interim entry.
- Filed debt: `sap-c48` (cmd/spawn loop copied), `sap-6vd`
  (TestTaskRunsThroughFlow flake), `sap-uuc` (pin-less test dialer),
  `sap-paa` (Transition/Attempt into agent/docs).
- Wire spec + vectors (`sap-m80`); invariant 14 stated, not met.

## Suggested next steps

- `talos-config-oke7` (consume sap v0.1.1 / agent v0.1.0).
- `sap-i14` is unblocked (the parent as issue processor) — in
  `agent/docs` scope now.
