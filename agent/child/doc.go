// Package child is the agent half of a spawned child (ADR-0037,
// talos-config-e6pu.2; moved out of sap's actors/child by ADR-0013):
// an add-on to sap's generic child (github.com/marnyg/sap/actors/child)
// wired through its one seam, child.Options.OnGrants.
//
// An Agent serves #task, #steer and #abort to the parent, runs
// `pi --mode rpc` through agent/pirpc, and ships every record pi
// writes up the parent's agent-events stream facet as one long HTTP
// POST, chain-on-connect with the chain the Kit's Outfit granted at
// (parent, agent-events). The run's outcome is the stream's last line;
// the session JSONL follows as a PUT. The deadline — ctx end, lapse,
// #abort — closes pi's stdin and ends the upload cleanly. With a repo
// a task runs in a clone and its result is a branch + PR (workspace.go,
// Forge).
//
// The caller wires it before sap's child.Run — builds it, installs its
// handlers, adds its Facets to Options.Serves, sets Options.OnGrants
// to its OnGrants — and shuts it down once Run returns, which waits
// (bounded) for a live run's upload. Agent's doc has the pattern;
// agent/cmd/child is the binary that does it.
//
// Importers that also need sap's generic child alias it (sapchild).
package child
