# Invariants — the agent product

<!-- Properties that must always hold for the agent product. Short,
     declarative, falsifiable. The protocol's invariants
     (../../../docs/desired-state/invariants.md) hold here too — the
     product is one application on the protocol and may never weaken
     them. If a change would violate one, that change is wrong OR the
     invariant is wrong — never silently both. -->

1. **The agent is an outside application.** It uses only sap's
   exported packages and the written protocol — no `internal/` access,
   no protocol change made for its sake except a consumer-driven
   addition (ADR-0005 pattern) that any application could use.
   _(Confirmed by the owner 2026-11-29, grill-design on spike
   `sap-y7y`; protocol-scope ADR-0013. Enforced in part by the
   repo's dependency rule — `pre-push` refuses `marnyg/sap/agent` in a
   non-agent `go.mod` — which is the converse direction; see
   [`AGENTS.md`](../../../AGENTS.md).)_
