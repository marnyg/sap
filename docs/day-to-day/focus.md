# Current Focus — sovereign-actor protocol

<!-- Forward-looking for the protocol scope. ~20 lines. -->

**Now:** **the written definition is drafted** (`docs/spec/00–05` +
conformance vectors). Next is making the reference meet it: the
decoder deviations D1–D10 (`sap-9us`) and the mark's rooting D11
(`sap-l6h`, `sap-4vr`, model first). Product work (`sap-i14`)
continues in `agent/` under `agent/docs`.

**Toward goal:** `desired-state/goals.md` — *An open protocol*
(implementable from its written definition; invariant 14).

**Out of scope:**
- New protocol surface while the spec settles: the open market
  (`sap-5z5`), M5 money (`sap-6dt.1`), TEE attestation, `kckm`,
  `lm2a`, everything behind `4mg`.
- Moving `cert.Authorize`/`Bundle` out of `protocol/` (`sap-6h5`) until
  the hub's next change needs it.
