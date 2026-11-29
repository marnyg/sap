# Current Focus — sovereign-actor protocol

<!-- Forward-looking for the protocol scope. ~20 lines. -->

**Now:** **ship the split** — ADR-0013 steps 1–4 are on main (the
`agent` module, the `OnGrants` seam, `AdmitStream` with pins,
`agent/docs`); release them (sap's four lockstep tags, then
`agent/v0.1.0`), then step 5 in talos-config (`talos-config-oke7`).
After that the product work (`sap-i14`) continues in `agent/` under
`agent/docs`, and the protocol scope turns to its written definition
(`sap-m80`).

**Toward goal:** `desired-state/goals.md` — *An open protocol*
(implementable from its written definition; its first application now
built from public seams only — invariant 14, agent invariant 1).

**Out of scope:**
- The open market of services (`sap-5z5`), M5 money (`sap-6dt.1`),
  TEE attestation, `kckm`, `lm2a`, everything behind `4mg`.
- Extracting cmd/spawn's shared loop into `actors/boot` helpers
  unless the two copies start to drift.
