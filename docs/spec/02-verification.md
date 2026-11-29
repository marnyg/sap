# 02 — Verification

Status: draft. Builds on [01](01-identity-and-certs.md). This document
fixes what a chain of certificates authorizes, how a verifier's clock
moves, and how a pinned identity rotates. It is the normative prose of
three models: `verification/quint/authorize.qnt`, `clock.qnt` and
`rotation.qnt` (the rule ↔ law table is at the end). Where this text
and a model disagree, that is a bug in one of them, and the model is
fixed first.

Verification is **offline and receiver-rooted** (invariant 2): every
input is either the verifier's own state or bytes the caller
presented. No step consults a registry, a ledger or the network.

## Inputs

A **receiver** `R` judges with its own state:

| | |
|---|---|
| `R.id` | the actor id `R` runs as |
| `R.consents` | certificates `R` signed and holds: the roots of every chain it accepts |
| `R.speakAs` | speak-as certificates naming `R` that `R` holds (principals `R` answers for) |
| `R.pins` | identities `R` has pinned ([Pins and rotation](#pins-and-rotation)); possibly none |
| `R.lw` | its low-water mark ([Time](#time)) |

and, per operation:

| | |
|---|---|
| `verb` | the verb `R` binds to the operation — chosen by `R`, never read from the caller's certificates. `invoke` for an envelope invocation unless `R` binds another verb to the facet; mandated facets fix theirs ([04](04-mandated-facets.md)) |
| `facet` | the facet invoked |
| `signer` | the authenticated presenter: the envelope's signer ([03](03-envelope.md)), or the transport peer key for a stream facet ([05](05-transport.md)) |
| `chain` | the links the caller presents, root-side first; possibly empty |
| `speakAs` | speak-as certificates the caller presents (untrusted) |
| `now` | the effective clock ([Time](#time)) |

`R.speakAs` (held, trusted) and the caller's `speakAs` (presented,
untrusted) are both sets of speak-as certificates with opposite roles;
an implementation MUST keep them apart.

A certificate is **live** at `now` iff its signature verifies under
its `iss` ([01](01-identity-and-certs.md)) and `exp > now`.

## Resolution

A key may sign on behalf of a principal through a speak-as (root
ADR-0018). Because any wallet can sign a speak-as naming any key, a
signer resolves to a **set** of principals, and every rule below
quantifies over one member of that set — never comparing two resolved
sets for equality or overlap (authorize.qnt FINDING, mutant m14).

`resolve(c, speakAs, groups)` for a certificate `c` signed by key `K`:

1. Start with `{K}` — direct issuance is one vouching path.
2. Add `s.iss` for every `s ∈ speakAs` with `s.can = speak-as`,
   `s.aud = K`, `s` live, `c.can ∈ s.cav.verbs`, and every name in
   `groups` in `s.cav.groups`. For a chain link, `groups` is `[g]` if
   `c.aud = group:g` and empty otherwise. The speak-as's own
   `delegable` is not consulted; resolution is one hop (a resolved
   principal is not resolved further).
3. If `R.pins` is non-empty, apply the **pin hop**: remove every
   principal that is the address of some pin, then add the address of
   every pin that [admits](#pins-and-rotation) some principal from
   step 2's set. An address `R` has pinned is thus reachable only
   through its pin: after a rotation the old root key no longer
   resolves to the identity, the new one does, and a dead pin admits
   no one. Pins are the receiver's alone; nothing a caller presents
   creates, moves or kills one.

## Attenuation

`attenuate(parent, child)` computes the effective authority of `child`
under `parent` (invariant 5):

- It fails if `parent.cav.delegable` is false, or `child.can ≠
  parent.can`, or either is `rotate-root`.
- `iss`, `aud`, `can`, `iat` and `delegable` are the child's.
- `target` is the intersection, except that `["*"]` on one side yields
  the other side (ADR-0004); `["*"]` on both stays `["*"]`.
- `facet`, `groups`, `verbs` and `endpoints` are the set
  intersections.
- `postage` is monotone: the parent's if set, else the child's. If both
  are set and differ, the result is **tainted**.
- `exp` is the minimum.
- A taint on either side carries to the result.

## Chain verification

`verifyChain(R, verb, chain, speakAs, signer, facet, now)` accepts or
rejects. `verb = rotate-root` rejects outright: a rotation is a
transition, never a chain (invariant 6).

**Roots (rule 1).** Every `c ∈ R.consents` with `c.iss = R.id`,
`c.can = verb`, a valid signature, and `c.cav.target ≠ ["*"]` is a
candidate root (a consent must name the receiver concretely, ADR-0004).
Each candidate is folded independently; there may be several. With
none, the chain is unrooted — unverifiable, not denied (invariant 2).

For one root `c`:

1. **Skip a presented root.** If `chain` is non-empty and `chain[0]`
   has the same signature bytes as `c`, drop `chain[0]`. (A caller may
   present what it holds without knowing which receiver-signed
   certificates are consents; same signature means same certificate.)
2. **Fold (rule 2).** `eff := c`. For each link `l` in order:
   `l.can = verb`; `l`'s signature verifies; some principal in
   `resolve(l, speakAs, groups(l))` equals `eff.aud` (so a group or
   `*` audience can never be followed); then `eff := attenuate(eff,
   l)`. Any failure rejects this root.
3. **Effective checks (rule 4).** `eff.cav.target` contains `R.id`, or
   a principal `P` for which `R.speakAs` holds a live speak-as with
   `iss = P` and `aud = R.id` (a speak-as the *caller* presents widens
   nothing, ADR-0003; a surviving `*` names no one). `facet ∈
   eff.cav.facet`. `eff` is not tainted. `eff.exp > now`.
4. **Audience binding (rule 3).** On `eff.aud`, the last link's
   audience:
   - `group:<g>` — the chain verifies but binds no one in the core:
     this root yields a **group verdict**, which rejects unless a
     profile resolves it ([Annex A](#annex-a-membership-profile-informative)).
   - `*` — bound iff `eff.cav.postage ≠ ""` (the frontdoor; the stamp
     itself is checked by the envelope layer, [03](03-envelope.md)).
     Without postage, `*` binds no one (fail closed).
   - an actor id — bound iff it equals `signer`, or some `s ∈ speakAs`
     has `s.can = speak-as`, `s.iss = eff.aud`, `s.aud = signer`, `s`
     live and untainted, and `verb ∈ s.cav.verbs`.

The chain is **accepted** iff some root yields a bound verdict. The
**effective certificate** handed to the operation is that of the
first bound verdict, in `R.consents` order, with empty `postage`;
failing that, the first bound verdict. So postage is due iff every
bound verdict carries it — a caller some consent names outright is not
a stranger, whatever order consents are held in.

### Errors

Only accept/reject is normative. The reference reports the failure of
the root that got furthest through the fold; vectors name it in
`expect.error` for diagnosis:

| Name | Failure |
|---|---|
| `unrooted` | no candidate root |
| `verb` | a link's `can` differs from the root's |
| `signature` | a link's signature does not verify |
| `linkage` | a link's signer does not resolve to the previous audience |
| `not-delegable` | a link follows a `delegable: false` certificate |
| `target` | the effective target does not name `R` or a principal it answers for |
| `facet` | the effective facet set omits `facet` |
| `postage-conflict` | two links set different postage (a taint) |
| `unknown-caveat` | the effective certificate is otherwise tainted |
| `expired` | `eff.exp ≤ now` |
| `aud-unbound` | the last audience binds neither `signer` nor, with postage, anyone |
| `group-aud` | only group verdicts |
| `rotation-not-chain` | `verb` is `rotate-root` |

## Time

Every guarantee above is `exp > now`. `now` is the **effective clock**
`max(local, R.lw)` (invariant 9, root ADR-0019): the local clock is an
unauthenticated input; the low-water mark bounds how far a rolled-back
clock can resurrect expired certificates.

- `R.lw` starts at 0 (or a persisted value) and only grows.
- After a check — accepted or not — `R` MUST fold into `R.lw` the
  `iat` of every certificate **rooted** at it, and MUST NOT fold any
  other: `R.lw := max(R.lw, iat)`. The check itself is judged with the
  `now` from before the fold (update first, then judge holds *across*
  checks, not within one).
- `iat` never enters authority, attenuation or liveness: a future
  `iat` is legal.
- The mark is a safe-to-lose cache: losing it (a restart) degrades to
  the local clock, never to a stronger grant.

A certificate is **rooted** at `R` iff its signature verifies and it
sits on a chain rooted at `R` — **signature-only provenance**, under
any verb. Whether anything is expired at `now` is irrelevant, and so
are delegation scopes (`verbs`, `groups`, `facet`, `target`). The
rooted set is the least set such that:

1. every certificate in `R.consents` that `R.id` signed is rooted;
2. a presented certificate — a link of `chain` or a member of
   `speakAs`, never a `rotate-root` — whose signature verifies is
   rooted if its `iss` is the audience of a rooted certificate that is
   `delegable`, or of a rooted speak-as;
3. a presented speak-as whose signature verifies is also rooted if its
   `iss` is the audience of *any* rooted certificate (the audience-side
   speak-as of rule 3 binds through it).

The order certificates are presented in does not matter. A stranger's
self-signed certificate is never rooted, so no connecting peer can
push `R.lw` forward; a party `R` has named, directly or down a chain,
can — that is the price of judging with evidence it signed.

## Pins and rotation

A verifier that commits to an identity holds a **pin** (ADR-0010):
the identity's address and its epoch-0 [policy](01-identity-and-certs.md#policies),
plus every rotation it has verified. Its **view** is derived, never
stored: fold from the pin one epoch at a time.

**A rotation verifies** (address `A`, entering epoch `e` from policy
`prev`) iff it is a non-empty set of `rotate-root` certificates that
all share one body — identical canonical bytes with `iss` blanked —
with `aud = A`, `cav.epoch = e`, `cav.prev = hash(prev)` and a valid
`cav.policy`; every signature verifies; every `iss` is a guardian of
`prev`; and the distinct issuers number at least `prev.k`.

**Assembly** — gathering the `k` signatures — must finish while the
body is live (`exp > now`). Holding a verified rotation never reads
`exp`: an expired rotation still proves its transition (invariant 6).

**Holding** a rotation that verifies keeps it, whether or not it
chains yet (it may chain, or kill, once an earlier epoch arrives); one
that does not verify is not held. Rotations are keyed by `(epoch,
hash(prev), hash(next))`: the same transition with other signers is
the same rotation.

**The view** starts at epoch 0 with the pinned policy. At epoch `e`
with current policy `p`, the candidates are the held rotations with
`epoch = e` and `prev = hash(p)`: none ends the fold; one advances it
to `(e, next)`; more than one distinct `next` is **equivocation** —
the view is dead, and stays dead for every later showing until the pin
is rebuilt out of band. Equivocation that the fold never reaches
(an invented or not-yet-rooted `prev`) kills nothing. The fold does not
depend on the order rotations were shown.

A pin **admits** key `K` iff its view is alive and the current
policy's `root` is `K`: only the current root delegates, old roots die
with their epoch, a dead identity admits no one. Resolution's pin hop
([Resolution](#resolution)) applies it.

Durability is the verifier's: a pin that loses its held rotations
revives a dead identity at epoch 0 and re-accepts a rotated-away root
until shown the chain again. Unlike the mark, the held rotations are
not safe to lose, and SHOULD be persisted.

## Rule ↔ law

| Rule | Model laws |
|---|---|
| roots (rule 1) | `authorize.qnt` invChainRootIsReceiverConsent, invChainWildConsentRootsNothing, invChainVerbIsRoot, invReceiverRooted |
| fold (rule 2) | invChainLinked, invChainHotKeyNeedsSpeakAs, invChainForgedLinkRejects, invChainVerbUniform, invChainNotDelegableStops |
| audience (rule 3) | invChainAudBindsSigner, invStarFailsClosedWithoutPostage, invAudSpeakAsCoversVerb |
| effective (rule 4) | invChainTargetsAnswerable, invBundleSpeakAsNeverWidensTarget, invWildcardTargetNeverWidens, invChainFacetMatches, invChainExpiredLinkRejects, invChainUnknownCaveatRejects |
| attenuation | invEffectiveIsIntersection, invEndpointsIntersect, invPostageMonotone, invPostageConflictRejects, invChainMonotone |
| pin hop | invTrivialPinsPreserveVerdicts, invNewRootAdmittedViaPin |
| time | `clock.qnt` invLWCoversHonestSeen, invResurrectionBounded, invHonestCorrectClockAccepted, invNoAcceptBeyondLocal, invStrangerNeverAdvances, invStrangerNeverAccepted |
| rotation | `rotation.qnt` invThiefNeverAdvances, invMonotone, invRootedAdvance, invEquivocationKills, invDeadOnlyByRootedEquivocation, invDeadAcceptsNothing, invOldRootDiesOnAdvance, invExpiredRotationStillProves, invHonestChainReaches |

## Annex A: membership profile (informative)

Not part of the core protocol. It is one consumer's connection-level
check (the talos hub's), kept in the reference as `cert.Authorize`
over a `cert.Bundle`, and modelled by the remaining laws of
`authorize.qnt` (invMember\*, invSpeakAs\*, invGrant\*, invGroup\*,
invBlocklistRejects, invIdentityFromMember, invUnknownAlpnRejects,
invFacetMatchesAlpn). Whether it stays in `protocol/` is `sap-6h5`.

A connecting peer presents `{member, grants[], speak_as[]}`. The
receiver maps the negotiated transport class to a facet (unknown
rejects), then requires: a live `member` certificate whose `aud` is the
peer key and whose issuer resolves — through the presented speak-as,
with the member's `groups` — to a principal holding a live, delegable
`invoke` consent from the receiver that targets it; the peer not
blocklisted; and some grant that, as a one-link `invoke` chain with the
peer as signer, verifies under [Chain verification](#chain-verification)
— where a group verdict for `group:g` is resolved iff the **same**
consented principal that roots the grant's chain also vouches for the
member certificate and the member's `groups` contain `g`. The
connection is attributed to `{peer, member.cav.name,
member.cav.groups}`, from the member certificate only.

The core gives `member`, `cav.name`, `cav.groups` and `group:`
audiences no meaning beyond what this document states; a core
verifier rejects a group verdict.

## Vectors

[`protocol/testdata/vectors/chains.json`](../../protocol/testdata/vectors/chains.json)
— `cases[]`, each `{name, note, receiver: {id, consents, speak_as,
pins}, verb, facet, signer, now, chain, speak_as, expect}`. Pins are
`{address, policy0, rotations: [{epoch, prev, certs}]}`, held in order.
`expect.ok` is the verdict; for an accepted chain `expect.eff` gives
the effective `{aud, target, facet, postage, delegable, exp}` (compare
the arrays as sets); `expect.mark` is the verifier's mark after the
check, from 0 — the greatest `iat` over the rooted certificates;
`expect.error` is informative.

[`protocol/testdata/vectors/rotations.json`](../../protocol/testdata/vectors/rotations.json)
— one `pin` and `steps[]` shown to it in order, each `{rotation,
verdict, reason?, view: {epoch, root, hash, dead}, admits: [{key,
admits}]}`; `verdict` is `ok` (on the chain from the pin),
`not-rooted` (held, not reached), `equivocation` (held, dead) or
`invalid` (not held; `reason` informative). `assembly[]` checks the
assembly-time `exp` rule.

Both files carry their private keys in `keys[]`, as `certs.json` does.
