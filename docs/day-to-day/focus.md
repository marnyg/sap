# Current Focus — sovereign-actor protocol

<!-- Forward-looking for the protocol scope. ~20 lines. -->

**Now:** **the agent product split, ADR-0013** (Proposed 2026-11-29) —
the agent leaves the `actors` module for `github.com/marnyg/sap/agent`
before `sap-i14` grows it; the parent track resumes after. Steps, each
releasable: `sap-5m0` (chain-on-connect + `AdmitStream` with pins in
`protocol/actor`; a live bug fix) → `sap-7kr` (`Options.OnGrants`
seam) → `sap-nm5` (module, images, tags) → `sap-nf7` (`agent/docs`);
talos follows (`talos-config-oke7`).

**Toward goal:** `desired-state/goals.md` — *An open protocol*
(implementable from its written definition; its first application
built from public seams only — invariant 14, `sap-m80`).

**Out of scope:**
- The wire spec itself (`sap-m80`) and the open market of services
  (`sap-5z5`) — both downstream of the split.
- M5 money (`sap-6dt.1`), TEE attestation, `kckm`, `lm2a`, and
  everything behind `4mg` — unchanged from before.
