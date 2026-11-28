# sap — the sovereign-actor protocol

A network of **sovereign actors**: an actor's identity is a keypair, it
is reached by identity rather than by address, all authority is one
primitive — the delegation certificate `{iss, aud, can, cav, iat, exp,
sig}` — verified offline and rooted at the receiver, and an actor can
rent compute from another actor to spawn children it funds. The design
sketch is [`docs/sovereign-actor-protocol.md`](docs/sovereign-actor-protocol.md);
the checkable form is [`docs/desired-state/`](docs/desired-state/), the
decisions [`docs/technical/adrs/`](docs/technical/adrs/).

## Layout

| Path | What | Module |
|---|---|---|
| `protocol/` | the protocol itself: certs and chain verification, envelopes, the actor runtime, postage, lighthouse, spawning, provisioning. C-free, no platform SDK | `github.com/marnyg/sap/protocol` |
| `iroh-go/` | the in-house iroh binding (iroh-ffi → uniffi-bindgen-go), cgo | `github.com/marnyg/sap/iroh-go` |
| `iroh-transport/` | the protocol's Transport over iroh | `github.com/marnyg/sap/iroh-transport` |
| `actors/` | the runnable side: platform drivers (k8s, docker), the child, the parent (agent backend), the relay's admission gate, the `cmd/` binaries (build tag `iroh`) and their images | `github.com/marnyg/sap/actors` |
| `actors/net/` | the protocol network's public surface: a fly app running the lighthouse with the relay behind its gate (`marnyg-sap-net`) | — |
| `verification/quint/` | the protocol's models (authorize, clock, rotation) | — |

## Building

Everything native is built by nix (`flake.nix` header lists the
targets): the iroh library and relay are pinned in
`iroh-go/nix/sources.nix`. The Go modules replace each other by
relative path inside this repo; consumers require them by tag
(`<module>/vX.Y.Z`, all four tagged together).

```sh
nix build .#protocol-tests       # protocol/, -race
nix build .#iroh-transport       # against a local relay, -race
nix build .#actors-bin           # binaries + the tagged suite
nix shell --inputs-from . nixpkgs#quint -c verification/quint/check.sh run
```

## Consumers

[talos-config](https://github.com/marnyg/talos-config)'s hub (a homelab
provisioning and mesh system) is the first: it requires `protocol` and
`iroh-transport` by tag and takes this flake as an input for
`iroh-ffi-static` and `iroh-relay-static`. Nothing here imports it, and
the network (`actors/net`) needs neither it nor any cluster.

For working on both at once, a gitignored `go.work` in the consumer
pointing at a local checkout of this repo:

```sh
go work init . ../sap/protocol ../sap/iroh-transport ../sap/iroh-go
```
