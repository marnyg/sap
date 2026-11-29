// Package agent is the agent product (ADR-0037; ADR-0013 made it an
// outside application): a parent that rents one child per session from
// a provisioner, hands it a #task, and keeps the event stream and the
// session — and the child that runs pi for it. Built from sap's
// exported packages only (protocol, iroh-transport, actors); nothing
// in sap imports this module (AGENTS.md, the dependency rule).
//
// parent (the backend: store, flows, the web UI), child (the agent
// add-on to sap's generic child), pirpc (pi's RPC mode), and the
// binaries cmd/parent, cmd/sap (the HTTP CLI), cmd/child (the agent
// child) and cmd/agent-spawn (the direct session). cmd/ binds iroh
// behind build tag `iroh`, compiled and tested by
// `nix build .#agent-bin`; the rest tests untagged.
package agent
