# Handoff — sovereign-actor protocol

<!-- "Where we left off" for the protocol scope. Overwritten per session.
     Deployment (talos/hub/fly) context lives in the root handoff. -->

## Last session

2026-11-29 — first session in the extracted repo.

- Gates green on the extracted tree (go test protocol/actors, both nix
  builds, quint run). `sap-ml5` closed (board refresh verified live).
- **`sap-7vu` fixed** (`46c20ea`): `#task` dials the parent's
  agent-events facet before the ack, so an unreachable parent fails the
  session with the reason instead of leaving it running. The earlier
  dial widened a pre-existing race — the first events POST can beat
  the ack — and `Store.SetRun`'s check-then-write made the loser 403
  the stream; `SetRun` is one statement now.
- **Grill-design on the agent product split** (spike `sap-y7y`,
  closed): ADR-0013 Proposed (`8600bc0`) — `agent` module
  `github.com/marnyg/sap/agent` with its own tags, `Options.OnGrants`
  seam in the generic child, chain-on-connect's bundle +
  `(*Actor).AdmitStream` (with pins) in `protocol/actor`, `cmd/spawn`
  keeps the protocol instrument, `agent/docs` scope. **Invariant 14**:
  the protocol is its written definition.

## Loose threads

- **Live bug `sap-5m0`**: `parent.Admit` and `cmd/spawn` verify the
  agent-events preamble without `Pins` — a stream facet judges a
  pinned identity by pre-ADR-0011 resolution. Step 1 of ADR-0013.
- Wire spec + conformance vectors don't exist (`sap-m80`); invariant
  14 is stated, not yet met.
- `sap-b33.1` (repo picker) awaits the owner's browser check.
- After-ack upload loss is still detected only by `Abort` ("no task is
  running"); a parent-side `#status` poll would close it (noted on
  `sap-7vu`, not filed).
- Older protocol threads are beads: `sap-7t9` (ADR-0011 edges),
  `sap-d05` (rotation edges), `sap-l6h` (`w0ur`, clock mark on
  publish/relay links), `sap-d0z`; ADR-0012's four undecided items.
- talos side of the split: `talos-config-oke7` (after `sap-nm5` +
  `sap-nf7`).

## Suggested next steps

- `sap-5m0` → `sap-7kr` → `sap-nm5` → `sap-nf7` (ADR-0013 steps 1–4,
  each releasable; `sap-i14` unblocks after step 4). Accept ADR-0013
  when step 3 lands.
- A rotation has never run live: a CLI that assembles k guardian certs
  into `talos/pins/` before `sap-7t9`'s unsealIssuer thread can be
  checked.
