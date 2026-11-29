# 00 — Conventions

Status: draft. Applies to every document in this directory.

## Requirements language

The key words MUST, MUST NOT, SHOULD, SHOULD NOT and MAY are to be
read as described in RFC 2119 and RFC 8174 when, and only when, they
appear in capitals.

An **emitter** is a peer producing a record; a **decoder** is a peer
parsing one it received; a **verifier** is a peer deciding whether a
decoded record carries authority. One peer is usually all three.

## Fail closed

Every unknown is a rejection, never a silent drop: an unknown key, an
unknown verb, an unknown identifier scheme, an unknown postage scheme,
a malformed value. A decoder that cannot fully understand a record
MUST reject the whole record. (Invariant 4, invariant 5; the
authorize model's `cav.unknown ⇒ reject`.)

## JSON

Every record is a single JSON text (RFC 8259) that is also I-JSON
(RFC 7493): UTF-8, no lone surrogates, unique keys.

A decoder MUST reject:

- a text that is not exactly one JSON value (trailing data rejects);
- an object with a key the record's definition does not name, or a
  key whose case differs from the definition (keys match byte for
  byte);
- an object with a duplicate key;
- `null` in any position, unless the record's definition says the
  value may be `null`;
- a value of the wrong JSON type (a number where a string is defined,
  and so on).

Whitespace between tokens and the order of keys in a *received* text
carry no meaning. Signatures are never computed over received text:
they are computed over the canonical form (below), which a verifier
rebuilds from the decoded values.

## Integers

JSON numbers in this protocol are integers. A decoder MUST reject a
number with a fraction, an exponent, or a leading `+`, and MUST reject
an integer outside the I-JSON exact range
−(2^53−1) … 2^53−1. (The canonical form serializes numbers as IEEE-754
doubles; outside that range two values share one rendering and a
signature would cover a value other than the one on the wire — ADR-0006.)
Fields narrow the range further where they say so.

Times are Unix seconds, never milliseconds or finer.

## Canonical form

The bytes a signature covers are the **JSON Canonicalization Scheme**
(JCS, RFC 8785) serialization of a record-specific object, built from
the decoded values — never the received bytes. JCS fixes: no
whitespace; object keys sorted by their UTF-16 code units (every key
in this protocol is ASCII, so this is byte order); strings escaped
per RFC 8785 §3.2.2.2 (only `"`, `\` and U+0000–U+001F are escaped,
the short forms `\b \t \n \f \r` where they exist and `\u00xx`
lowercase otherwise; everything else, non-ASCII included, is literal
UTF-8); integers as plain decimal.

Each record defines its canonical object exactly: which keys, which are
always present, how absent values render (empty arrays as `[]`, empty
strings as `""` — never `null`, never omitted unless the record says
so). Array element order is preserved as the emitter wrote it; arrays
that are semantically sets are still signed in the order given, unless
the record says it sorts them.

## Encodings

- **Hex** is lowercase, two digits per byte, no separators. A decoder
  MUST reject uppercase hex. Where a field accepts an optional `0x`
  prefix it says so; nowhere else is one allowed.
- **Base64** is RFC 4648 §4 (standard alphabet, `=` padding), used
  where a record carries opaque bytes inside JSON.
- **Hashes:** SHA-256 (FIPS 180-4) and Keccak-256 (the original
  Keccak submission's padding as used by Ethereum, *not* NIST SHA3-256).

## Versioning

There is no version field. A record's canonical form is its version:
a new key changes the signed bytes, and a decoder that predates it
rejects the record (fail closed) rather than misreading it. Vocabulary
therefore grows only by **verb-scoped or presence-scoped additions**
that leave every existing record's canonical bytes untouched (the
pattern of the caveat vocabulary's v2–v4 and of the envelope's
`postage` key). An addition that would move existing bytes is a new
protocol, not a revision.

## Identifier strings

Actor identifiers, the audience forms and the facet-name convention
are defined in [01](01-identity-and-certs.md#actor-identifiers).

## Vectors

None for this document directly; every layer's vector file exercises
these rules (see each document's **Vectors** section).
