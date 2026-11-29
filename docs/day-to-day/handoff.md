# Handoff — sovereign-actor protocol

<!-- "Where we left off" for the protocol scope. Overwritten per session.
     Deployment (talos/hub/fly) context lives in the root handoff. -->

## Last session

2026-11-29 (night) — the protocol's written definition, drafted
(`sap-m80` spike → `sap-a5f`, `sap-yyw`, `sap-2z4`, `sap-5d3`,
`sap-6g2`; invariant 14).

- `docs/spec/00–05` (`024838d`, `da96457`, + the mark fix): conventions,
  identity/certs, verification (+ membership-profile annex,
  informative), envelope/reply/status/postage, mandated facets,
  transport (iroh, stream facets, relay admission). The spec is
  **stricter than the reference**; every gap is a row D1–D11 in
  `docs/spec/README.md`, tracked as `sap-9us` (D1–D10) and
  `sap-l6h`/`sap-4vr` (D11).
- `protocol/conformance` (test-only package) generates and checks
  `protocol/testdata/vectors/{certs,chains,rotations,envelopes}.json`
  from fixed keys/times; `certs.json` cross-checked by an independent
  Python implementation. `flake.nix`'s protocol-tests fileset now
  includes `protocol/testdata`.
- Decisions: relay gate presentation is protocol (`sap-d8y`);
  `facethttp` is application (`sap-408`); spec 02 § Time follows
  invariant 9's letter, the reference's narrower rooting is a
  deviation (`sap-nr7`).

## Loose threads

- 04 and 05 have no vectors of their own (they lean on 01–03 and the
  reference's tests). Facet-payload vectors would be the next increment.
- The membership profile (`cert.Authorize`/`Bundle`) stays in
  `protocol/` for now — `sap-6h5`. `facethttp` moves out — `sap-dnj`.
- `sap-i14` closed as built (talos ADR-0043, deployed `a082862`); what
  it left: `sap-e49` (live confirmation), `sap-fcw` (name the product),
  `sap-lw6` (beads → product import, after `sap-h54`), plus `sap-a7o`.

## Suggested next steps

- `sap-9us`: tighten the reference decoders to the spec (D1–D10) —
  each fix adds a `reject` vector and drops a README row; it moves
  every downstream vendorHash, so batch it.
- `sap-l6h` + `sap-4vr` together: model first (`clock.qnt` /
  `authorize.qnt`), then `rootCerts`; `markDeviations` in
  `chains_test.go` goes empty.
- `sap-e49`: file one real task on the deployed parent and walk it to
  `ready` (agent scope).
