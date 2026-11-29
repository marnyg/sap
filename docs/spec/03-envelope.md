# 03 — Envelope, reply, status, postage

Status: draft. Builds on [01](01-identity-and-certs.md) and
[02](02-verification.md). This is the messaging layer: one capability
invocation is one signed **envelope**, answered by at most one signed
**reply** (ADR-0001). How the bytes move is [05](05-transport.md).

Delivery is deliberately weak (invariant 12): at-most-once,
best-effort. A receiver MAY drop an envelope without replying (a full
mailbox); a sender that needs the effect retries with a new `seq`.

## Envelope

| Key | Type | Meaning |
|---|---|---|
| `from` | actor id | the signer |
| `to` | `{target, facet}` | `target`: the receiving actor id; `facet`: the facet invoked |
| `seq` | integer, 1 … 2^53−1 | the sender's counter towards `to.target` |
| `payload` | base64 | opaque to the protocol; the facet's |
| `proof` | array of certificate | the caller-carried proof: chain links and speak-as certificates, in the sender's order |
| `loc` | certificate or `null` | optional: the sender's own `reach-me-at` record (discovery piggyback) |
| `postage` | string | optional: a postage token ([below](#postage)); **present only when non-empty** |
| `sig` | hex | the signature by `from` |

Every key but `postage` is always present; `loc` is `null` when absent
(the one place `null` is legal), `payload` is `""` when empty.
Certificates inside an envelope — in `proof` and `loc` — are JSON
objects in their [wire form](01-identity-and-certs.md#wire-form).

### Canonical form

The signed bytes are the JCS serialization of the envelope **without
`sig`**, keys

    {"from","loc","payload",["postage",]"proof","seq","to":{"facet","target"}}

where each certificate in `proof` and `loc` is rendered as its full
wire object — every key including its own `sig` (the chain is data the
sender commits to), `sig` as lowercase hex **without** a `0x` prefix,
the rotation keys only on `rotate-root` — and then canonicalized with
the rest. `postage` is inside the signature, so it cannot be stripped
or swapped.

The envelope's **wire form** SHOULD be the same canonical form with
`sig` included; a decoder accepts any key order (00). The envelope's
**hash** is `SHA-256` of the canonical form *with* `sig` — rebuilt from
the decoded values, never taken over received bytes — and is what a
reply's `re` carries.

### Sending

- `seq` MUST be in 1 … 2^53−1 (ADR-0006; larger values are not exact
  under JCS) and MUST strictly increase per `(from, to.target)`: a
  sender never reuses a `seq`, even for an envelope that was rejected
  or dropped. Gaps are fine. A sender that loses its counters SHOULD
  re-seed from a clock in seconds, milliseconds or microseconds —
  never nanoseconds.
- `proof` carries the links the sender holds towards `to.target`
  (root-side first; the receiver supplies its own consent, 02) and the
  speak-as certificates needed to resolve their signers, mixed in one
  array. The receiver partitions it by verb: `speak-as` certificates
  are the presented `speakAs`, everything else is the `chain`, each in
  the order given.

### Receiving

A receiver `R` checks an inbound envelope in this order and stops at
the first failure, which decides its answer:

| # | Check | On failure |
|---|---|---|
| 1 | the text decodes (00, 01) | close the stream, no reply |
| 2 | `sig` verifies under `from` over the canonical form | close the stream, no reply |
| 3 | `to.target = R.id` | reply `wrong-target` |
| 4 | `seq` in 1 … 2^53−1 | reply `rejected` |
| 5 | `seq` > `R`'s mark for `(from, R.id)`; **the mark advances to `seq` here**, whatever later checks decide | reply `replay` |
| 6 | if `loc` is present: `can = reach-me-at`, `iss = from`, `exp > now`, signature verifies (`aud` is not judged; endpoints are opaque) | reply `bad-loc` |
| 7 | the chain ([02](02-verification.md)) with `signer = from`, `facet = to.facet`, `verb` as `R` binds it to the facet | reply `unauthorized` |
| 8 | if the effective certificate carries `postage`: the token checks ([below](#postage)) | reply `postage` |
| 9 | `R` has a handler for `to.facet` | reply `unknown-facet` |
| 10 | the handler succeeds | reply `error` |

and otherwise replies `ok` with the handler's body. After step 7,
accepted or not, `R` folds rooted certificates into its clock mark
(02 § Time). The `seq` mark is a small volatile counter (invariant 8):
losing it reopens the replay window only until the sender's
certificates expire. A valid `loc` MAY update `R`'s location cache for
`from`.

Steps 1–2 close without a reply because nothing authenticated is there
to bind one to. Step 5 before 6–8 is what makes a `seq` spent by the
sender's own signature: nothing a third party does can burn a
sender's numbers, and nothing can be replayed after a rejection.

A receiver MAY reply `postage` right after step 3 when the envelope
carries no token and every consent of `R` for the facet's verb and
facet demands postage — the answer step 8 would reach, earlier, and
without advancing the mark (so a sender cannot tell which path ran;
it never reuses a `seq` either way).

## Reply

| Key | Type | Meaning |
|---|---|---|
| `re` | hex | the request envelope's hash |
| `from` | actor id | the replier |
| `payload` | base64 | the [status](#status) |
| `loc` | certificate or `null` | optional: the replier's own `reach-me-at` |
| `sig` | hex | the signature by `from` |

Its canonical form is the JCS serialization without `sig`,
`{"from","loc","payload","re"}`; its wire form SHOULD be that with
`sig`. A reply carries no proof: the open stream is the invitation —
only the requester could have opened it.

A requester accepts a reply iff its signature verifies under `from`,
`re` equals the hash of the envelope it sent, `from` equals that
envelope's `to.target`, and `loc`, if present, passes step 6 with
`from` the replier.

## Status

Every reply's `payload` is a **status**: a JSON object

| Key | Type | |
|---|---|---|
| `code` | string, non-empty | from the table below |
| `msg` | string | optional: human-readable detail, never parsed |
| `body` | base64 | optional: the facet handler's answer (on `ok`) |

| Code | Meaning |
|---|---|
| `ok` | the handler ran; `body` is its answer |
| `wrong-target` | step 3 |
| `replay` | step 5 |
| `bad-loc` | step 6 |
| `unauthorized` | step 7 |
| `postage` | step 8 |
| `unknown-facet` | step 9 |
| `error` | step 10 |
| `rejected` | any other rejection (step 4 included) |

`bad-sig` is reserved and never sent (step 2 closes instead). A
requester treats any code but `ok`, including one it does not know, as
a failure. The status is not separately signed — the reply's signature
covers it — and need not be canonical. A facet's answer therefore
travels as base64 in `body`, inside the status JSON, inside the
reply's base64 `payload`.

## Postage

The stranger's stamp (ADR-0007): unsolicited delivery costs the sender
more than it costs the receiver. `cav.postage` is a **requirement**
string; a **token** in the envelope meets it. A requirement whose
scheme a verifier does not know rejects (fail closed); an unknown
stamp is no stamp. There is no spent-token set: re-sending a stamped
envelope is a replay that step 5 catches.

The token binds to the **postage preimage**: `SHA-256` of the
envelope's canonical form with `sig` and `postage` both removed — 32
bytes, good for exactly one envelope content.

### `pow:<bits>` (v0)

- `<bits>` is a decimal integer 1 … 64, no sign, no leading zeros.
- The token is lowercase hex of a non-empty nonce; emitters use 8
  bytes.
- It checks iff `SHA-256(preimage ‖ nonce)` has at least `<bits>`
  leading zero bits (most significant bit of the first byte first).

The recommended frontdoor requirement is `pow:22` (ADR-0007): about
2^22 hashes for the sender against one signature check to refuse an
unstamped envelope. It is a default, not a law; each receiver chooses
its own in its frontdoor certificate.

## Vectors

[`protocol/testdata/vectors/envelopes.json`](../../protocol/testdata/vectors/envelopes.json):

- `envelopes[]` — `{name, note, signer, wire, canonical, hash,
  postage_preimage}`: `wire` is the canonical form with `sig`;
  `hash` and `postage_preimage` are hex.
- `replies[]` — `{name, note, signer, request, wire, canonical,
  accept}`: `request` names an envelope; `accept` is the requester's
  verdict.
- `statuses[]` — `{name, payload, code, body?}`: a reply payload as
  text, and what it decodes to.
- `postage[]` — `{name, note, require, preimage, token, ok, reason?}`.
- `scenarios[]` — `{name, note, receiver, verbs, now, steps[]}`: steps
  apply in order to one receiver whose `seq` marks start empty; each
  `{note, wire, outcome}` where `outcome` is `closed` (no reply), the
  status code replied, or `accept` (reaches the facet's handler).
