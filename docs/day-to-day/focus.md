# Current Focus — sovereign-actor protocol

<!-- Forward-looking for the protocol scope. ~20 lines. -->

**Now:** **the split is done** — released (sap v0.1.1, `agent/v0.1.1`)
and deployed in talos-config (`oke7`, ADR-0013 step 5 confirmed
2026-11-29). The product work (`sap-i14`) continues in `agent/` under
`agent/docs`; the protocol scope turns to its written definition
(`sap-m80`).

**Toward goal:** `desired-state/goals.md` — *An open protocol*
(implementable from its written definition; its first application now
built from public seams only — invariant 14, agent invariant 1).

**Out of scope:**
- The open market of services (`sap-5z5`), M5 money (`sap-6dt.1`),
  TEE attestation, `kckm`, `lm2a`, everything behind `4mg`.
- Extracting cmd/spawn's shared loop into `actors/boot` helpers
  unless the two copies start to drift.
