# The sovereign-actor protocol — specification

This directory is the protocol's **normative definition** (invariant 14:
the protocol is its written definition; `protocol/` is a reference
implementation of it, never the only definition). Anything a peer must
emit or accept is specified here; an application's own formats (its
facets, its stream payloads) are its own spec, never this one.

The *why* lives elsewhere: goals and invariants in
[`../desired-state/`](../desired-state/), decisions in
[`../technical/adrs/`](../technical/adrs/), the narrative in
[`../sovereign-actor-protocol.md`](../sovereign-actor-protocol.md).
This directory states *what*, cites the why, and does not argue.

## Documents

| File | Layer | Status |
|---|---|---|
| [`00-conventions.md`](00-conventions.md) | notation, JSON, canonical form, encodings, versioning | draft |
| [`01-identity-and-certs.md`](01-identity-and-certs.md) | actor ids, signature schemes, the certificate, policies | draft |
| `02-verification.md` | chain verification, clock mark, rotation, pins; membership-profile annex (informative) | planned (`sap-yyw`) |
| `03-envelope.md` | envelope, reply, the status wrapper, postage | planned (`sap-2z4`) |
| `04-mandated-facets.md` | `#renew`, `#frontdoor`, `#publish`/`#lookup`, `#spawn`/`#extend`/`#kill`, `#birth` | planned (`sap-5d3`) |
| `05-transport.md` | stream framing, the iroh binding, chain-on-connect, relay admission | planned (`sap-6g2`) |

Out of scope by decision: HTTP over a stream facet (`facethttp`) is
application layer (`sap-408`).

## Conformance vectors

[`protocol/testdata/vectors/`](../../protocol/testdata/vectors/) — one
JSON file per layer, generated from fixed keys and fixed times by
`protocol/conformance` (`go test ./conformance -update`) and checked
against the reference on every test run. Both signature schemes are
deterministic, so every signature in them is byte-exact: an
implementation that signs the same fields with the same key MUST
produce the same bytes. Each spec document has a **Vectors** section
naming its file and fields.

A vector is evidence, not definition: where a vector and the prose
disagree, the prose wins and the disagreement is a bug.

## Reference implementation status

Where `protocol/` is more lenient than this text, the text is the
protocol and the leniency is listed here until fixed. A conforming
peer never relies on a listed leniency.

| # | Spec rule | Reference today |
|---|---|---|
| D1 | object keys match exactly (00 §JSON) | `encoding/json` matches keys case-insensitively (`"ISS"` decodes as `iss`) |
| D2 | duplicate keys reject (00 §JSON) | accepted, last one wins |
| D3 | every cert key is present (01 §Wire form) | absent keys decode as zero values |
| D4 | `null` rejects (00 §JSON) | `null` decodes as the zero value |
| D5 | hex is lowercase (00 §Encodings) | `sig` accepts uppercase hex |
| D6 | integers within ±(2^53−1) (00 §Integers) | `iat`/`exp` outside it decode and are silently rounded in the canonical bytes |
| D7 | secp256k1 `s` is low (01 §eth) | high-`s` signatures recover and verify (malleable); emission is low-`s` |

Each fixed deviation gains a `reject` vector.
