// Package conformance holds the protocol's conformance vectors and the
// tests that keep the reference implementation and the vectors in
// lockstep (invariant 14: the protocol is its written definition,
// docs/spec/; this module is one implementation of it).
//
// The vectors live in protocol/testdata/vectors/*.json, outside any
// package, so an implementation in another language can read them
// without touching Go. Every vector is generated from fixed keys and
// fixed times through the exported API only (both signature schemes
// are deterministic: Ed25519 by construction, secp256k1 by RFC 6979),
// so signatures are byte-exact.
//
// Each layer's test does two things:
//
//   - regenerate the file in memory and require it to equal the
//     checked-in bytes — a change to the reference that moves a byte on
//     the wire fails here first;
//   - check every vector in the file against the implementation the
//     way a second implementation would (decode, canonical bytes,
//     signature, re-encode).
//
// Regenerate after an intended wire change, and say so in the spec:
//
//	go test ./conformance -update
//
// The package has no non-test code by design.
package conformance
