// Package actors is the runnable side of the sovereign-actor protocol:
// the platform drivers a provisioner renders leases through
// (driver/k8s, driver/docker), the child's life on the beat (child),
// the admission gate in front of the network's relay (relaygate,
// protocol ADR-0012), boot (the binaries' shared start, public so an
// application module can use it), and the binaries (cmd/provisioner,
// cmd/lighthouse, cmd/child; cmd/spawn is the acceptance run's parent
// on a laptop). Its own Go module, as iroh-transport/ is, so protocol/
// never imports a platform SDK (ADR-0009). The agent product is not
// here: it is the agent module (agent/, ADR-0013), which imports this
// one and is never imported by it. Everything but cmd/ and boot/ is
// C-free and tests untagged; cmd/ and boot/ bind iroh behind build tag
// `iroh`, compiled and tested only by
// `nix build .#actors-bin` (AGENTS.md's quality-gate caveat applies) —
// as is relaygate's one tagged test, which runs the gate in front of
// the real relay (`scripts/test-iroh.sh actors` locally).
package actors
