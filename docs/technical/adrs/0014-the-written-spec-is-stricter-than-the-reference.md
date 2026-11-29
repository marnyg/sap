# ADR-0014: The written spec is stricter than the reference; gaps are numbered deviations, vectors are golden evidence

- Status: Accepted 2026-11-29 (owner; proposed the same day after
  drafting `docs/spec/00–05`, spike `sap-m80`).
- Date: 2026-11-29
- Related: invariant 14 (the protocol is its written definition),
  invariant 5 (fail closed), invariant 9 (the mark — decision
  `sap-nr7`), spike `sap-m80` and its tasks `sap-a5f`, `sap-yyw`,
  `sap-2z4`, `sap-5d3`, `sap-6g2`; decisions `sap-d8y` (relay
  admission is protocol), `sap-408` (`facethttp` is application);
  `sap-9us` (D1–D10), `sap-l6h`/`sap-4vr` (D11), `sap-6h5` (the
  membership profile's home).

## Context and Problem Statement

Invariant 14 says the protocol is its written definition and
`protocol/` one implementation of it. Until 2026-11-29 the definition
was the Go code plus scattered package docs, ADRs and models. Writing
it down (`docs/spec/00–05`) forced a question at every rule: when the
code accepts more than the design intends — case-insensitive JSON
keys, duplicate keys, out-of-range integers silently rounded inside
signed bytes, malleable high-`s` signatures, a clock mark rooted more
narrowly than invariant 9 says — does the spec describe the code, or
the design? And how is "a second implementation agrees" checked
without it reading the Go?

## Decision Drivers

- Invariant 14: a peer must be buildable from the text alone.
- Invariant 5: every unknown rejects; leniency in a decoder is a
  parser differential between implementations, not a convenience.
- The reference is deployed (talos hub, the agent): tightening it
  moves every downstream vendorHash and must be batched, not done
  inline with the writing.
- No authority may hide in the test harness: whatever checks
  conformance must use the exported API a consumer uses.

## Considered Options

### Option A: describe the reference as it is

The spec states what `protocol/` accepts today, leniencies included.

- Pros: spec and code agree on day one; no deviation list.
- Cons: freezes accidents as protocol (Go's `encoding/json` quirks
  become the wire rule other languages must imitate); D6 — a cert whose
  signed bytes differ from its wire value — would be normative;
  contradicts invariant 9's letter (the mark).

### Option B: fix the reference first, then write the spec

- Pros: no gap ever exists.
- Cons: blocks the definition on a release of all four modules plus
  the agent; the inventory that finds the leniencies *is* the
  spec-writing, so the order is circular.

### Option C: the spec is the design; gaps are numbered deviations

The text states the strict, fail-closed rule. Where the reference is
laxer, the gap is a row (D1, D2, …) in `docs/spec/README.md`, tracked
by a bead, removed when fixed. Conformance vectors are generated from
the reference through its exported API (`protocol/conformance`,
test-only), checked on every run, and carry only what the text
requires; a rule the reference does not yet meet is pinned by an
independent implementation of the rule in the test, with the known
deviating cases listed (e.g. `markDeviations`, D11).

- Pros: the text is what another implementation builds against; gaps
  are visible, counted and owned; vectors catch any wire drift in the
  reference (golden files) and flip to exact as deviations are fixed.
- Cons: for a while the reference is not fully conforming; vectors
  for not-yet-met rules need a second implementation of that rule in
  the test.

## Decision Outcome

Chosen: **Option C**, because it is the only one that keeps invariant
14 honest without freezing implementation accidents into the
protocol.

Rules that come with it:

- Only the verdict is normative; the reference's error names are in
  the vectors as informative diagnostics.
- A vector is evidence, not definition: where a vector and the text
  disagree, the text wins and the disagreement is a bug.
- Normative vs informative is explicit: the membership profile
  (`cert.Authorize`/`Bundle`) is an informative annex (spec 02 Annex
  A); `facethttp` is application layer and out of the spec.

### Consequences

- Easier: a second implementation has text plus byte-exact vectors
  (both signature schemes are deterministic; `certs.json` was
  cross-checked by an independent Python implementation).
- Easier: any change that moves a wire byte fails
  `protocol/conformance` first — the spec must be updated with it.
- Harder: every deviation fix (`sap-9us`) is a protocol-module
  release; batch them.
- Follow-up: D1–D11; facet-payload vectors for 04; a second binding
  only as a new section of 05.

### Confirmation

Right if deviations shrink to zero without the text changing to meet
the code, and if a non-Go implementation passes the vectors without
reading `protocol/`. Wrong if a deviation fix breaks a deployed peer
in a way the text did not predict — that would mean the text
described a protocol nobody runs.
