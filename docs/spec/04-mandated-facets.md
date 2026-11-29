# 04 — Mandated facets

Status: draft. Builds on [03](03-envelope.md). These are the facets a
peer must speak to take part in a protocol role: renewal (every
actor), public reachability, rendezvous (a lighthouse and its
members), and spawning (a parent, its provisioner, its child). Each is
an **ordinary facet**: admitted by an ordinary chain ([02](02-verification.md)),
answered with an ordinary status ([03](03-envelope.md#status)). None is
a verifier special case.

## Common rules

- Every payload and every `ok` body below is a JSON object (00). It is
  not separately signed: the envelope or reply signature covers it.
  Certificates inside are wire objects ([01](01-identity-and-certs.md#wire-form)).
- A handler refusal is a status `error` whose `msg` is a human-readable
  reason. The reasons quoted below are the reference's; a requester
  MUST NOT parse them.
- **Verb:** the verb the receiver binds to the facet (02 § Inputs) is
  `invoke` unless stated.
- "Live" and "the location rule" are shared:

  **Location rule** — a `reach-me-at` certificate `loc` is valid for
  actor `id` at `now` iff `loc.can = reach-me-at`, `loc.iss = id`,
  `loc.exp > now`, and its signature verifies. `aud` is not judged
  (`*` by convention); `cav.endpoints` are opaque transport hints
  ([05](05-transport.md#endpoint-hints)). Of two valid records for one
  actor the one with the greater `iat` wins.

## `#renew` — the renewal beat

Every actor exposes `#renew` (invariant 6: revocation is expiry; every
credential is re-signed on its relationship's beat). Asking requires a
chain to `(grantor, #renew)` like any facet; holding a certificate the
grantor signed does not by itself authorize asking.

**Request**

    {"items": [{"cert": <certificate>, "want": <certificate>?}, …]}

`cert` is a currently held certificate the grantor issued; `want`,
optional, proposes a same-or-narrower replacement. `want` MUST decode
as a certificate; its `iss`, `iat`, `exp` and `sig` are ignored (a
requester copies the held certificate's and changes `cav`).

**Response** — one result per item, in order:

    {"results": [{"cert": <certificate>} | {"error": "<reason>"}, …]}

For each item the grantor `G` (the receiver) answers with a fresh
certificate iff all hold, in order:

1. `cert` decodes. (`malformed`)
2. `cert`'s signature verifies and its `iss` is `G`; or a hot key `G`
   vouches for through a live speak-as `G` holds (`iss = G`, `aud =
   cert.iss`, `verbs ∋ cert.can`); or a key some principal `P` vouches
   for through a live speak-as in the request's proof, where `G` holds
   a live speak-as `P → G` — both covering `cert.can`. (`not issued by
   this actor`)
3. `cert.exp > now`. (`expired`)
4. `cert.aud` is the envelope's `from`, or a principal with a live
   speak-as in the proof naming `from` and covering `invoke` (02 rule 3,
   audience side). (`aud is neither the caller nor a principal it
   speaks for`) A caller renews its own certificates only.
5. If `want` is given: same `aud` and `can` as `cert`, `delegable` not
   gained, and `attenuate(cert, want)` (02) equals `want`'s caveats
   exactly. (`requested caveats are not same-or-narrower`)

The fresh certificate is `cert` (or `want`'s caveats), `iss = G`,
`iat = now`, `exp = now + ttl`, newly signed; `ttl` is the grantor's
choice (the reference defaults to the held certificate's own
lifetime). If `cert` was one of `G`'s own consents, `G` holds the fresh
one beside it so the holder's next chain still roots. Every reply
carries the grantor's current location in `loc`, so a holder whose
grantor moved learns it on the beat.

## `#frontdoor` — public reachability

The well-known facet a stranger may invoke (ADR-0007). It is opened by
the receiver's **frontdoor consent**:

    {iss: R, aud: "*", can: invoke,
     cav: {target: [R], facet: ["#frontdoor"], postage: <requirement>}}

An empty chain under it binds anyone (02 rule 3); the stamp is due by
03 step 8. `aud: "*"` without postage binds no one, so a frontdoor
consent MUST name a requirement. The payload and body are the
receiver's own (an application format). Going dark is not re-minting
it; exposure to an issued frontdoor consent lasts until its `exp` —
mint it with the lifetime of the location record it is published
beside.

## `#publish`, `#lookup` — the lighthouse

A lighthouse `L` is an ordinary actor serving a directory of location
records (ADR-0007). A **network** is a founder `F` holding `L`'s
consent `publish {target: [L], facet: ["#publish"], delegable: true}`;
`F` issues members publish-caps `{iss: F, aud: member, can: publish,
cav: {target: [L], facet: ["#publish"]}}`. Several founders may share
one `L`.

### `#publish` (verb `publish`)

**Request** — `{"loc": <certificate>?, "frontdoor": <certificate>?}`;
an absent or `null` key carries no value, and an empty payload is
`{}`. Without `loc` the envelope's own `loc` is used.

`L` keys the record by the envelope's `from` and accepts it iff the
location rule holds for `from`, and a `frontdoor`, if given, is a
frontdoor consent of `from` exactly as above (`target: [from]`,
`facet: ["#frontdoor"]`, postage named, live, signature verifies). An
older record (by the location's `iat`) never replaces a newer one. A
lighthouse MAY bound its directory; it then refuses a *new* publisher
when full and never evicts a live record to make room. **Body:**
empty.

### `#lookup`

**Request** — `{"ids": [<actor id>, …]}`, non-empty: a directory is
queried by identity, never enumerated.

**Body** — `{"records": {<id>: {"loc": <certificate>, "frontdoor":
<certificate>?}}}` for every requested id with a live record; others
are absent. Who may look up is policy: whoever holds a grant to `(L,
#lookup)` — members-only by founder grants, or public by a frontdoor-
shaped consent with postage. A client trusts a record by its own
signature (the location rule), never by the lighthouse: a lying
lighthouse can withhold, never forge.

## Spawning

A parent `P` rents compute from a **provisioner** `V` — an ordinary
actor with three facets — and the newborn child `C` mints its key on
that compute and exchanges a one-time nonce for its first certificates
(ADR-0008, ADR-0009; invariant 13: the provisioner knows leases, never
births).

### `#spawn`, `#extend`, `#kill` — the provisioner

| Facet | Request | Body |
|---|---|---|
| `#spawn` | `{"image": <ref>, "params": <any JSON>, "until": <Unix s>}` | `{"lease": <string>}` |
| `#extend` | `{"lease": <string>, "until": <Unix s>}` | `{"until": <Unix s>}` (the deadline now in force) |
| `#kill` | `{"lease": <string>}` | empty |

- `image` names code by digest, never by tag: `<name>@sha256:<64
  lowercase hex>`. (`image is not name@sha256:<digest>`)
- `params` is opaque to `V` and injected into the container unread.
  A parent puts the [intro](#intro) there.
- `until > now` (`until is not in the future`); `#extend` may shorten.
- The **owner** of a lease is the `from` of its `#spawn`; `#extend` and
  `#kill` from anyone else are refused (`lease belongs to another
  actor`), as are unknown leases and leases not running.
- **Leases are passive:** `V` kills a lease whose deadline passes.
  Only `#extend` moves it; a parent that stops extending — or dies —
  lets its children lapse.

### Intro

The bootstrap artifact `P` injects as `#spawn` `params`:

    {"parent": <P>, "location": <certificate>, "consent": <certificate>,
     "nonce": <string>, "relay": <certificate>?}

A child accepts an intro iff: `parent` is a valid actor id; `nonce`
is non-empty; `location` satisfies the location rule for `parent`
(the sanctioned raw-address exception, invariant 11: signed and
expiring); `consent` is a **birth consent** — `iss = parent`, `can =
invoke`, `aud = "*"`, postage named, `target = [parent]`, `facet =
["#birth"]`, live, signature verifies; and `relay`, if present, is a
**relay birth link** — `iss = parent`, `can = relay`, `aud = "*"`,
postage named, `facet = ["#relay"]`, `target` exactly one actor id
(the relay), live, signature verifies ([05](05-transport.md#relay-admission)).

The birth consent's lifetime is the **birth window**; `P` sends
`#spawn` with `until` = its `exp`. A birth that has not arrived when it
passes is lost (GC by lapse).

### `#birth` — the parent

`C` mints its key and sends `P` an ordinary envelope to `#birth`,
presenting the birth consent as its proof and paying its postage; the
envelope's own signature binds `C`'s key to the nonce, and its `loc`
is `C`'s first location record.

**Request** — `{"nonce": <string>}`.

`P` binds the nonce to the first key that presents it: a re-knock by
the same key is answered again with the same kit; any other key is
refused (`nonce is bound to another key`), as is an unknown nonce
(`unknown nonce`).

**Body** — the **starter kit**:

    {"grants": [[<certificate>, …], …], "locations": [<certificate>, …]}

`grants` are chains, root-side first, each ending at `C`;
`locations` are location records for actors those chains name. A
child accepts a kit iff every chain is non-empty, every certificate in
it verifies and is live, every chain's last `aud` is `C`, and it holds
**the mandated chain** — one whose last link is issued by `P` with
`target ∋ P` and `facet ∋ "#renew"`: `C`'s renewal edge to its parent.
If the intro carried a relay birth link, the kit MUST also hold a
`relay` chain from `P` to `C` for that relay and facet `#relay`.

Everything else in a kit is the parent's choice. `C` then mints its
own consent to `P` for whatever facets it serves (`P → C` authority
never crosses the wire, invariant 3). The lease rides the beat: when
`P` re-issues `C`'s certificates on `#renew` it extends `C`'s lease to
the latest re-issued `exp`.

## Vectors

None yet: the facet payloads are plain JSON over the layers 01–03
vectors cover. The shapes above are checked by the reference's own
tests (`protocol/actor`, `lighthouse`, `provisioner`, `spawn`).
