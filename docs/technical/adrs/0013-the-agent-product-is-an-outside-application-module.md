# ADR-0013: The agent product is an outside application in its own module; the generic child takes add-ons through one grants callback

- Status: Accepted 2026-11-29 (owner; proposed the same day in the
  grill-design on spike `sap-y7y`). Built by a swarm the same day,
  steps 1–4 on main: `sap-5m0` (`41acccb`, AdmitStream with pins),
  `sap-7kr` (`c7cc272`, the OnGrants seam), `sap-nm5` (`04b885c`, the
  `agent` module, images, pre-push rule), `sap-nf7` (`b27992a`,
  `agent/docs`). Step 5 (talos-config) is `talos-config-oke7`.
- Date: 2026-11-29
- Related: invariant 14 (the protocol is its written definition,
  confirmed in the same session), ADR-0005 (consumer-driven runtime
  additions — the pattern step 1 follows), ADR-0011 (pins — the rule
  the duplicated stream admission dropped), talos ADR-0037 (the parent
  actor is the agent backend), talos ADR-0043 (the parent is an issue
  processor; its `spawn -prompt` path "survives unchanged"), talos
  ADR-0052 (this repo's extraction), `sap-i14` (names the product;
  blocked on this), `sap-5z5` (open market of actor services — the
  direction this keeps open), `sap-m80` (the normative wire spec).

## Context and Problem Statement

The repo is the protocol and its runnable side. About 11.2k of the
18.2k lines in the `actors` module are one application: the LLM coding
agent — the parent's task engine, flows, Forgejo PRs, OIDC, store and
web UI (`actors/parent`), the child's task facets and workspace
(`actors/child/task.go`, `workspace.go`), the pi RPC client
(`actors/pirpc`), the pi image (`actors/sandbox`) and the binaries
(`cmd/parent`, `cmd/sap`, half of `cmd/spawn`). The rest are reference
implementations of protocol roles: provisioner, drivers, lighthouse,
relay gate, the generic child, `cmd/spawn`'s acceptance run.

The two are braided:

- `child.Run` switches into the agent when `Options.Task.PiBin` is set;
  `cmd/child` does so by default (`SAP_PI`), and reads `FORGEJO_*`.
- `cmd/spawn`, the reference parent the acceptance runs and ADR-0008/
  0009 are written against, carries the agent's `-prompt/-repo/…`
  path.
- Chain-on-connect's bundle (`Preamble`) lives in `actors/child`, and
  its admission rule is re-assembled in `parent.Admit` and
  `cmd/spawn` — both without `Pins`, so a stream facet judges a pinned
  identity by pre-ADR-0011 resolution (`sap-5m0`).
- The protocol's domain model describes the agent's Uploader, while
  the product's own model (Parent, Session, Workspace, Project, Goal,
  Flow, Persona, Task) lives in talos-config, one of its consumers.
- The sandbox image carries one deployment's layout (`kubectl -n ai`,
  `agent.yaml`, talos issue ids).
- The four modules are tagged together, so a UI change in the parent
  is a new protocol tag.

The agent earned its place as the dogfood driver — spawn-as-lease,
chain-on-connect, resumable streams and relay admission were shaped by
it — but nothing about that needs it inside the generic module. And
the protocol's direction (`sap-5z5`: anyone builds producers and
consumers, discovers, pays) needs the first application to be built
the way a stranger would build one.

## Decision Drivers

- **Invariant 14**: anything a peer must emit or accept is protocol and
  specified; an application's own formats are its spec. The split must
  not leave product formats in protocol-shaped code, nor protocol rules
  copied into product code.
- **The acceptance test**: a third party can build the agent from
  sap's exported packages and the written protocol alone.
- **One place for the generic child's life** — lapse, renewal, relay
  presentation — so no add-on re-implements it.
- **Keep the dogfood pressure**: protocol and product still change
  atomically in one repo while the protocol moves.
- **Releases decoupled**: a product change does not tag the protocol.
- **Consumers barely notice**: talos-config's driver outfit, secrets
  and `spawn -prompt` path keep working with renamed images/binaries.

## Considered Options

The seam (how the agent attaches to the generic child):

1. **`Options.OnGrants(copy of a.Grants, parent hints)`** — chosen.
2. An `Extension` interface (`Install`, `OnBorn`, `OnRenew`,
   `Shutdown`).
3. Inverted control: the child exports Born and the beat as steps, the
   add-on writes its own loop.

Chain-on-connect's bundle and admission rule:

1. **`protocol/actor`** (`EncodePreamble`/`DecodePreamble`,
   `(*Actor).AdmitStream`) — chosen.
2. A generic `actors/` package.
3. `protocol/facethttp`.

Where the product lives:

1. **An in-repo module `github.com/marnyg/sap/agent`, own tags** —
   chosen.
2. Packages inside the `actors` module.
3. Its own repo now.
4. A brand name (or `product/`, `app/`) as the path.

`cmd/spawn`:

1. **Split: sap keeps the protocol instrument, the agent half becomes
   the product's direct-session binary** — chosen.
2. All of it to the product.
3. Retire the direct path (everything through the parent).
4. A plugin hook in `cmd/spawn`; folding the direct session into
   `cmd/sap`.

Docs:

1. **An `agent/docs/` sub-scope, moved with the code** — chosen.
2. Product docs left in talos-config.
3. One scope with an "Applications" section.

## Decision Outcome

**The agent is an outside application in its own module.**

- **Seam.** `child.Options` gains `OnGrants func(grants
  map[actor.GrantKey][]cert.Cert, parentHints []string)`, called on
  `Run`'s goroutine with a shallow copy (chains are replaced, never
  edited in place) right after Born — before the relay presentation,
  keeping the 2026-11-28 ordering fix — and after every successful
  renewal. Extra facets ride the existing `Options.Serves` with
  handlers the caller installs; shutdown is the caller's once `Run`
  returns. `Options.Task`, `newAgent` and the facet switch leave
  `actors/child`. The `Extension` interface was three methods more
  than the coupling needs; inverted control would make every add-on
  re-implement lapse and relay presentation.
- **Chain-on-connect in the protocol.** The preamble wire format and
  `(*Actor).AdmitStream(peer, facet, preamble)` — decode,
  `VerifyChain` under the actor's consents, speak-as **and pins**, the
  verb from `a.Verbs[facet]` (invoke by default, as the envelope
  path), `Observe(verified)` — move to `protocol/actor`, an
  ADR-0005-style addition that leaves the verifier untouched. Per
  invariant 14 the bundle format and rule are also written into the
  spec (`sap-m80`). A generic `actors/` package was ruled out because
  every caller re-assembling actor state is how pins were dropped;
  facethttp is the wrong layer.
- **Module.** `github.com/marnyg/sap/agent` in `agent/` — named for
  what it is; `sap-i14`'s brand renames the path only at the own-repo
  move, when it changes anyway. In: `actors/parent`, the child's task
  facets and workspace (`agent/child`), `pirpc`, the pi image, and the
  binaries `parent`, `sap`, `child` (the agent child, today's
  environment contract) and the direct-session binary (today's
  `spawn -prompt` flags). sap keeps `protocol/`, `iroh-*`, and in
  `actors/` the provisioner, drivers, lighthouse, relay gate, keyfile,
  the generic `cmd/child` (`#ping`; no `SAP_PI*`, `SAP_WORKDIR`,
  `FORGEJO_*`) and `cmd/spawn` as the protocol instrument.
  `actors/cmd/internal/boot` becomes a public package (Go forbids
  `internal/` across modules).
- **Images.** `sap-actors`: child (generic), provisioner, lighthouse.
  `agent-child`: pi + the agent child. `agent-parent`: the parent alone
  (pi's ~450 MB closure never ships with it). The batch (`pi -p`) and
  interactive tmux modes, and everything `agent.yaml`, move to
  talos-config, layered on `agent-child`.
- **Release.** sap's four modules stay lockstep; `agent` tags
  `agent/vX.Y.Z` on its own cadence, keeps relative `replace` lines,
  and its `require` lines name a tagged sap version. One flake carries
  the agent outputs. An agent change needing an unreleased protocol
  change ships as: tag sap, then agent.
- **Dependency rule.** `protocol`, `iroh-*` and `actors` never import
  `agent`. Stated in `AGENTS.md` (beside "nothing in this repo may
  import a consumer"), enforced by `pre-push` refusing
  `marnyg/sap/agent` in a non-agent `go.mod`. Not a protocol invariant
  — repo layout is not a property of the protocol.
- **Docs.** `agent/docs/` is a sub-scope (same layout; ADRs from
  0001). In: the Uploader (from this model; the Facet entry keeps a
  product-free example), and from talos-config Parent (renamed —
  "parent" is a protocol role here), Session, Workspace, Project,
  Goal, Flow, Persona, Task. talos keeps Sandbox and Agent run and
  points at `agent/docs`. talos ADR-0037/0043 stay as history, linked
  from the agent scope's ADR-0001. The agent scope's **invariant 1**
  (confirmed 2026-11-29): *the agent is an outside application — it
  uses only sap's exported packages and the written protocol; no
  `internal/` access; no protocol change for its sake except a
  consumer-driven addition (ADR-0005 pattern) that any application
  could use.*

**Sequence** — each step releasable, gates green:

1. `sap-5m0`: `AdmitStream` + preamble in `protocol/actor`;
   `parent.Admit` and `cmd/spawn` call it.
2. The `OnGrants` seam in `actors/child`; the agent moves onto it in
   place (a refactor tests can catch, before anything changes module).
3. The `agent` module: packages and binaries move, `boot` public,
   `cmd/spawn` and `cmd/child` split, images and flake outputs,
   `pre-push`, the `AGENTS.md` release rule. One change — half a
   module move does not build.
4. `agent/docs` with invariant 1, the Uploader, the talos entries — in
   or right after step 3, never before (docs must not describe a
   layout that does not exist).
5. talos-config: the batch/tmux modes, image refs, `agent-run.sh`'s
   binary name, the pointer. Then tag sap and `agent/v0.1.0`.

### Consequences

- Good: a product change no longer tags the protocol; the first
  application is built through public seams only — the proof the
  market direction (`sap-5z5`) needs; the stream admission rule exists
  once and carries pins; the generic child image cannot drift into
  needing pi; the protocol's model and docs read without the product.
- Bad: an agent change that needs a protocol change is two releases;
  the direct-session binary must rebuild what `cmd/spawn`'s main loop
  does (flags, lookup, renewal gate) unless those become generic
  helpers; talos-config takes a migration (images, binary name,
  modes, docs pointer).
- Neutral: the agent stays in this repo and this flake until
  `sap-i14` names it; moving it out later is a path rename plus a
  second flake.

### Confirmation

- Step 1: a test where a pinned, rotated identity presents over a
  stream facet resolves through its pin (it would not under the old
  `parent.Admit`); `parent.Admit` and `cmd/spawn` hold no
  `VerifyChain` call of their own.
- Step 2: the child and parent suites pass unchanged with the agent
  on `OnGrants`; `actors/child` has no reference to pi.
- Step 3: `go list -deps ./...` in `actors/`, `protocol/`, `iroh-*`
  names no `marnyg/sap/agent` package; the `pre-push` check refuses a
  planted `require`; `nix build .#actors-bin .#agent-bin
  .#iroh-transport` green; `cmd/spawn`'s acceptance run spawns the
  generic child from `sap-actors`.
- Step 5: a `#task` through the deployed parent settles with a PR from
  the `agent-child` image.

## Not decided

- What the product calls its Parent (`sap-i14`).
- How much of `cmd/spawn`'s main loop becomes generic helpers versus
  copied into the direct-session binary.
- Image names on the registry.
