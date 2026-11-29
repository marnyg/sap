# 05 — Transport

Status: draft. Builds on [03](03-envelope.md). The protocol is defined
at the signed-envelope layer (goals: deployment-independent transport):
anything that moves signed bytes between authenticated peers
qualifies. This document fixes the **abstract binding** every
transport provides, the one concrete binding v0 ships (**iroh**), the
**stream facet** with its chain-on-connect preamble, and **relay
admission**.

Interoperating today means speaking the iroh binding; another binding
is a new section here, never a change to 01–04.

## Abstract binding

A transport moves opaque byte strings between peers and authenticates
the peer's key. It knows nothing of envelopes, chains or facets.

- **One invocation is one bidirectional stream** (ADR-0001 ruling §6).
  The request envelope is the stream's **whole send side until the
  sender finishes it**; the reply is the whole return side until the
  replier finishes it. No length prefix, no multiplexing inside a
  stream, at most one message per direction.
- A receiver that closes a stream without replying sends nothing back
  (03 steps 1–2, or a dropped envelope); the requester observes the
  end of the stream with no message.
- The transport reports the **peer key** it authenticated. For an
  envelope the peer is informational — the envelope's signer is the
  authority, and signer ≠ peer is legal (which is why the `seq` mark,
  03, is load-bearing). For a stream facet the peer key *is* the
  signer.
- A transport MAY bound one message's size; it says what the bound is.

### Endpoint hints

`cav.endpoints` of a `reach-me-at` record and a dialler's hints are
**transport-tagged strings**: `<transport>:<detail>`. A transport
dials with the tags it owns and ignores every other tag; the protocol
never parses them. Raw machine addresses appear only inside such
short-lived, signed records (invariant 11).

## iroh binding

[iroh](https://github.com/n0-computer/iroh) endpoints over QUIC, with
TLS authenticating each side's Ed25519 key.

- **Identity.** An iroh endpoint id is a 32-byte Ed25519 public key;
  an `ed:` actor id is the hex of that key. An actor binds its iroh
  endpoint with its own Ed25519 key, so the peer id iroh reports is the
  caller's actor id with no further proof. Only `ed:` actors are
  reachable over iroh; an `eth:` principal speaks through an `ed:` hot
  key (02 § Resolution).
- **ALPN.** Every envelope stream uses the single ALPN
  `sovereign-actor/v1`; the facet travels inside the encrypted
  envelope, never in the ClientHello.
- **Framing.** One invocation is one QUIC bidirectional stream: the
  request is the stream's send side until FIN, the reply the return
  side until FIN. Streams between one pair of peers MAY share a QUIC
  connection. The reference bounds one message at 1 MiB (2^20 bytes);
  a peer SHOULD NOT send larger envelopes.
- **Endpoint tags.**
  - `iroh:udp=<ip>:<port>` — a direct UDP socket of the endpoint;
  - `iroh:relay=<url>` — the endpoint's home relay (an iroh relay URL).

  A dialler with none of its tags among the hints MAY fall back to
  its own discovery; the reference uses none beyond piggybacked
  location records.

## Stream facets

A stream facet lets an actor stand in front of a service that knows
nothing of actors. **The connection is the invocation**, authorized
once:

    dialler                                      acceptor
      connect(<facet ALPN>)    ──────────────►
      first bi-stream: preamble (one msg, FIN) ► verify (02)
      ◄─────────────────  "ok"  |  "refused: <reason>"
      every later bi-stream = one raw forward  ► the service

- A stream facet is identified by an **ALPN class of its own**, not
  `sovereign-actor/v1`. The ALPN routes; it never authorizes. The
  facet name the chain must reach is the acceptor's mapping from that
  class (by convention the class itself).
- The **preamble** is the first bidirectional stream's whole send side:

      {"chain": [<certificate>, …], "speak_as": [<certificate>, …]}

  both arrays present (possibly empty), decoded strictly (00).
- The acceptor verifies it exactly as an inbound envelope's proof
  ([02](02-verification.md)): its own consents, held speak-as and pins;
  the verb it binds to the facet (`invoke` by default); `signer` = the
  **transport-authenticated peer key**; `facet` as above; the
  effective clock — and folds rooted certificates into its mark on
  both outcomes. A chain whose effective certificate demands postage
  cannot be paid here: there is no envelope to stamp.
- The acceptor answers on the preamble stream's return side: the
  ASCII bytes `ok`, or `refused: ` followed by a short category (the
  caller is not trusted with diagnostics), then closes a refused
  connection. A preamble that does not decode is refused the same way.
- After `ok`, every further bidirectional stream the dialler opens is
  one raw forward to the service. What the bytes mean — HTTP or
  anything else — is the application's (decision `sap-408`), never
  this protocol's.

## Relay admission

A relay in front of sovereign actors admits a key to hold a connection
only if a `relay` chain rooted at the relay's own key admits it
(ADR-0012, decision `sap-d8y`). The relay's **gate** is a receiver `G`
whose id is the relay's actor id; an actor presents its chain to the
gate out of band, before it connects.

**Presentation** — HTTP `POST <relay URL>/relay/admit`, `Content-Type:
application/json`:

    {"id": <ed: actor id>, "chain": [<certificate>, …], "stamp": <token>?}

- `id` is the key that will connect; it MUST be an `ed:` id. The
  presentation is not authenticated and need not be: showing `X`'s
  chain admits `X`, and the relay later admits only the key that
  proves itself at connect.
- `chain` is the presenter's links (the gate prepends its own
  consent); no speak-as. The reference gate accepts at most 8 links.
- The gate runs [02](02-verification.md) with verb `relay`, facet
  `#relay`, `signer = id`, its own consents, at its effective clock.
- If the effective certificate carries `postage`, `stamp` must check
  against it ([03](03-envelope.md#postage)) with the preimage the ASCII
  bytes `sap-relay-admit/v1|<relay id>|<id>` — one stamp admits one key
  at one relay, however many hands a wildcard link passes through.

**Answer**

| HTTP status | Meaning |
|---|---|
| 200 | admitted; body `{"exp": <Unix s>}`, the time the gate holds the connection to (the effective `exp`) |
| 403 | refused: the chain does not admit `id`, or the stamp does not pay |
| 400, 413 | the presentation cannot be read |
| 503 | the gate's table is full (refusal, never eviction of a live entry) |

The gate's table is a cache of what grantees showed, never a registry:
an actor presents again whenever its chain is renewed, after any
refusal by the relay, and on its beat. Actors the gate's own consents
name directly present nothing. A gate ends a held connection when its
credential's `exp` passes.

The three callers are three chains: a **member** the relay's consent
names; a **child** with `[P → C relay]` from its kit (04); a
**newborn** with its intro's relay birth link `[P → "*" relay,
postage]` and a stamp, for one birth window.

## Vectors

None for this document: its contracts are framing and exchanges whose
contents are 02 and 03 vectors. The reference's checks are
`iroh-transport` (`nix build .#iroh-transport`: framing, stream
facets, the gate against the real relay binary) and
`actors/relaygate`.
