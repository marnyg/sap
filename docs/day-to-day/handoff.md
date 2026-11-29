# Handoff — sovereign-actor protocol

<!-- "Where we left off" for the protocol scope. Overwritten per session.
     Deployment (talos/hub/fly) context lives in the root handoff. -->

## Last session

2026-11-29 (evening) — ADR-0013 step 5: the agent split is deployed.

- sap `3084e60`, tagged `agent/v0.1.1`: `agent-child` is child-only
  (no tmux / batch mode, derivations `agent-child-*`, the
  `sandbox-agent-image` alias dropped); Transition + Attempt moved into
  `agent/docs` (`sap-paa`).
- Images pushed at `3084e60`: `agent-child@sha256:bf09f217…`,
  `agent-parent@sha256:cbe41372…`, `sap-actors@sha256:24004a8b…` (the
  two agent packages were private on first push — made public by hand).
- talos-config `00f56e3` + `d5556e5` (`talos-config-oke7`): consumes
  v0.1.1 / agent v0.1.1; the parent runs `agent-parent`; talos's own
  `agent-run` image layers the batch/tmux modes on `agent-child`.
  Confirmation met: session `0843f6e8` settled with PR #13 on
  `agents/scratch` from the `agent-child` digest.

## Loose threads

- Earlier the same day: ADR-0013 steps 1–4 (swarm), release at
  `65deed4` (v0.1.1 / `agent/v0.1.0`), broken windows `3a1bbb5`,
  decision `sap-8mk`.
- Filed debt: `sap-c48` (cmd/spawn loop copied), `sap-6vd`
  (TestTaskRunsThroughFlow flake), `sap-uuc` (pin-less test dialer).
- A new ghcr package is private by default and the API cannot flip it
  — any new image name needs the UI step before a consumer deploys it.
- Wire spec + vectors (`sap-m80`); invariant 14 stated, not met.

## Suggested next steps

- `sap-i14` (the parent as issue processor) — `agent/docs` scope.
- `sap-m80` for the protocol scope.
