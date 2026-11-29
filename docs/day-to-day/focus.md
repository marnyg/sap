# Current Focus — sovereign-actor protocol

<!-- Forward-looking for the protocol scope. ~20 lines. -->

**Now:** **the parent actor track** (picked over M5, 2026-11-29).
The repo stands alone since 2026-11-28 (talos ADR-0052), all four
modules at `v0.1.0`, gates green on the extracted tree. M1–M4 built
plus discovery, rotation (ADR-0010), pins (ADR-0011) and relay
admission (ADR-0012) — the relay gate runs on the protocol network
(`actors/net`, fly `marnyg-sap-net`). Order of work in `actors/parent`:
`sap-7vu` (a child that never reaches the parent shows only as a
session running until lapse), then the typed transition event and the
other `sap-a7o` edges; `sap-i14` (parent as issue processor) frames
the rest. Protocol threads (`sap-d0z`, `sap-7t9`, `sap-d05`) wait for
a model-first design session, not this track.

**Toward goal:** `desired-state/goals.md` — *Sovereign identity with a
survivable compromise story* (root capture is now bounded by the
identity's own policy, not "the one unrecoverable event"), *One
primitive* (rotation is k certs of the same shape), *Spawning as funded
enrollment*.

**Out of scope:**
- M5 money (`sap-6dt.1`): `payment`, tranches, the provisioner market (frontdoor /
  negotiated offers to `#spawn`).
- TEE attestation in the birth message; provider impersonation stays
  the stated v0 hole.
- Splitting the talos Provisioner along ADR-0009 (`kckm`); replacing
  the Phase-1 lighthouse view.
- Lighthouse lookup-cap in the intro (`lm2a`); the founder indirection
  (`-founder`) on the lighthouse binary.
- Address derivation that commits to the epoch-0 policy (CREATE2
  parameters), EIP-712 typed rotation bodies, the on-chain follower
  contract — all behind `4mg` / M5.
