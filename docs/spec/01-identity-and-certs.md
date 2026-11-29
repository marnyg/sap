# 01 — Identity and certificates

Status: draft. Builds on [00](00-conventions.md). Verification
semantics — what a chain of these certificates *authorizes* — are
[02](02-verification.md); this document fixes what a certificate *is*:
its identifiers, its bytes, and its signature.

## Actor identifiers

An actor is named by a string whose scheme prefix selects its
signature algorithm (invariant 1: the identity is the keypair).

| Scheme | Form | Key | Signature |
|---|---|---|---|
| `ed:` | `ed:` + 64 lowercase hex | the 32-byte Ed25519 public key (RFC 8032) | [ed](#ed-ed25519) |
| `eth:` | `eth:0x` + 40 lowercase hex | the 20-byte Ethereum address of a secp256k1 key | [eth](#eth-eip-191-personal_sign) |

A decoder MUST reject any other scheme, any other length, and
uppercase hex (a checksummed EIP-55 address is not an actor id; lower
it first). Validation is syntactic: whether an `ed:` key is a valid
curve point is discovered when a signature is verified under it.

Both schemes sign **the same bytes** — a record's canonical form — so
a record's meaning never depends on which kind of key signed it.

### `ed`: Ed25519

The signature is the 64-byte Ed25519 signature (RFC 8032 §5.1.6, pure
Ed25519, no context, no prehash) over the canonical bytes. A verifier
MUST apply RFC 8032 §5.1.7 and MUST reject `S ≥ L`.

### `eth`: EIP-191 personal_sign

The signed digest is

    keccak256( 0x19 ‖ "Ethereum Signed Message:\n" ‖ decimal(len(m)) ‖ m )

where `m` is the canonical bytes and `decimal(len(m))` is the byte
length of `m` in ASCII decimal without leading zeros (EIP-191 version
`0x45`). The signature is 65 bytes `r ‖ s ‖ v`: `r` and `s` big-endian
32-byte secp256k1 ECDSA scalars, `v` the recovery id.

- An emitter MUST produce `s ≤ n/2` (low-`s`) and SHOULD emit `v` as
  `0` or `1`; RFC 6979 deterministic nonces are RECOMMENDED (the
  vectors assume them).
- A verifier MUST accept `v ∈ {0, 1, 27, 28}` (27/28 is the wallet
  form, meaning 0/1) and reject any other `v`; MUST reject `r` or `s`
  zero or ≥ `n`, and `s > n/2`; recovers the public key from the
  digest, derives the address as the last 20 bytes of
  `keccak256(X ‖ Y)` over the 64-byte uncompressed point, and accepts
  iff it equals the address in the actor id.

## Audiences

A certificate's `aud` is one of:

- an actor id — the one actor the authority is delegated to;
- `group:<name>` with a non-empty `<name>` — every actor a member
  certificate places in that group (membership profile, 02 annex);
- `*` — anyone. Bindable only when the effective chain carries a
  postage requirement ([02](02-verification.md)); otherwise it admits no
  one.

## Facet names

A facet is a string naming a class of invocations at an actor. The
protocol attaches no syntax to it. Facets this specification mandates
begin with `#` ([04](04-mandated-facets.md)); applications SHOULD
follow the convention for envelope facets. Stream-facet names are the
transport's (an ALPN class, [05](05-transport.md)).

## The certificate

All authority is one primitive (invariant 1): `{iss, aud, can, cav,
iat, exp, sig}`.

| Key | Type | Meaning |
|---|---|---|
| `iss` | actor id | the issuer: the key that signed |
| `aud` | audience | to whom the authority is delegated |
| `can` | verb | what kind of authority, from the closed set below |
| `cav` | object | the caveats: every restriction, structured |
| `iat` | integer, Unix seconds | issued-at: a trust input to the clock mark only, never to authority (02) |
| `exp` | integer, Unix seconds | expiry; revocation is expiry (invariant 6) |
| `sig` | hex | the signature by `iss` over the canonical form |

### Verbs

`can` is a closed set (invariant 4); the verb never carries its
object — targets and facets are caveats. A decoder MUST reject any
other value.

| Verb | Authority |
|---|---|
| `invoke` | send invocations to the targets' facets |
| `speak-as` | `aud` (a key) acts for `iss` (a principal) within `cav.verbs` — hot keys (root ADR-0018) |
| `member` | membership-profile identity: `cav.name`, `cav.groups` (02 annex) |
| `reach-me-at` | a location record: `iss` is reachable at `cav.endpoints` |
| `publish` | publish location records at a directory (lighthouse) |
| `relay` | hold a connection on a relay (ADR-0012) |
| `rotate-root` | one guardian's vote in a root rotation ([below](#rotate-root)); a transition, never a chain link |

### Caveats

`cav` has a fixed key set. Every key is meaningful for some verbs and
carried — empty — by all.

| Key | Type | Empty | Meaning |
|---|---|---|---|
| `target` | array of actor id, or exactly `["*"]` | `[]` | the actors the authority reaches; `["*"]` = "this link does not narrow the target" (ADR-0004) |
| `facet` | array of string | `[]` | the facets it reaches |
| `delegable` | boolean | `false` | whether another chain link may follow this one |
| `verbs` | array of string | `[]` | speak-as: the verbs the delegated key may exercise |
| `endpoints` | array of string | `[]` | reach-me-at: transport-tagged opaque endpoints ([05](05-transport.md)) |
| `postage` | string | `""` | an opaque postage requirement ([03](03-envelope.md)); monotone over a chain |
| `name` | string | `""` | member: the member's durable name |
| `groups` | array of string | `[]` | member: the groups the member is in |

An absent set is **empty, not unconstrained**: `target: []` reaches no
one. `"*"` in `target` MUST be the whole array (`["*", id]` rejects);
no other caveat has a wildcard. `name`, `groups` and an `aud` of
`group:` carry no meaning in the core beyond attenuation; their
semantics are the membership profile's (02 annex, informative).

The `rotate-root` verb alone adds three keys:

| Key | Type | Meaning |
|---|---|---|
| `epoch` | integer ≥ 1 | the epoch this rotation enters |
| `prev` | 64 lowercase hex | the [policy hash](#policies) of the policy being left |
| `policy` | [policy](#policies) | the policy being entered |

A decoder MUST reject a `rotate-root` certificate missing any of the
three, and any other verb carrying any of them.

### Wire form

A certificate on the wire is a JSON object with exactly the keys
`iss, aud, can, cav, iat, exp, sig`, and `cav` an object with exactly
the caveat keys above (plus the three rotation keys on `rotate-root`
only). Every key is present; none is `null`. Key order and whitespace
are free. `sig` is hex of the raw signature (64 bytes for `ed`, 65 for
`eth`) and MAY carry a `0x` prefix (wallet tooling); an emitter SHOULD
NOT add one.

### Canonical form

The signed bytes are the JCS serialization ([00](00-conventions.md#canonical-form))
of the certificate **without `sig`**, every caveat present with its
empty value where unset:

    {"aud","can","cav":{"delegable","endpoints","facet","groups","name",
     "postage","target","verbs"},"exp","iat","iss"}

and, for `rotate-root` only,

    {"aud","can","cav":{"delegable","endpoints","epoch","facet","groups",
     "name","policy":{"guardians","k","root"},"postage","prev","target",
     "verbs"},"exp","iat","iss"}

with `policy` in its canonical form (guardians sorted and distinct,
[below](#policies)). Arrays keep the issuer's order otherwise.

A verifier MUST rebuild these bytes from the decoded values and verify
`sig` under the scheme of `iss`. A valid signature makes a certificate
authentic, not authoritative: expiry, caveats and chain rules are 02.

## Policies

An identity that can rotate its root commits to a **policy** (ADR-0010):
`{root, guardians, k}` — the root key that delegates, the guardian set
that rotates it, the threshold.

| Key | Type | Rule |
|---|---|---|
| `root` | actor id | |
| `guardians` | array of actor id | a set: order and repeats carry no meaning |
| `k` | integer ≥ 1 | fewer than `k` distinct guardians (none included) is legal: irrecoverable by choice |

Its **canonical form** is the JCS serialization of
`{"guardians":[…],"k":…,"root":…}` with `guardians` sorted (byte order)
and de-duplicated. Its **hash** is lowercase hex of
`keccak256(canonical form)`; it is what `cav.prev` carries and how
rotations chain. Consumers treat the hash as opaque: the JCS input is
a v0 choice an EIP-712 struct hash may replace (`sap-d05`).

### rotate-root

A rotation from epoch `e−1` to `e` is `k` `rotate-root` certificates
from distinct guardians of the policy being left, sharing one body
(everything but `iss` and `sig`): `aud` the identity's address, `cav`
= `{epoch: e, prev: hash(policy_{e−1}), policy: policy_e}`. How a
verifier folds rotations into a view, and what equivocation does, is
02.

## Vectors

[`protocol/testdata/vectors/certs.json`](../../protocol/testdata/vectors/certs.json):

- `keys[]` — `{name, scheme, private, id}`. `private` is the 32-byte
  RFC 8032 seed (`ed`) or secp256k1 scalar (`eth`), hex. Deriving `id`
  from `private` checks the identifier rules.
- `certs[]` — `{name, note, signer?, wire, decode, canonical?, verify?}`.
  `wire` is the exact received text. `decode` is `ok` or `reject`. For
  `ok`: `canonical` is the exact signed text and `verify` whether `sig`
  verifies over it under `iss`. A vector with `signer` is
  reproducible: signing the decoded fields with that key MUST yield
  the same `sig`; with the reference's emission choices (its key
  order, `v` as 0/1, no `0x`) it also yields `wire` byte for byte.
- `policies[]` — `{name, policy, canonical, hash}`.

Reject vectors cover only what the reference enforces today; the
deviations in the [index](README.md#reference-implementation-status)
gain vectors as they are fixed.
