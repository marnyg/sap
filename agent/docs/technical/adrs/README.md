# Agent ADRs

Architecture decisions scoped to **the agent product** (not the
protocol, not a deployment). Agent ADRs start at **0001** in this
scope.

- [0001](0001-the-agent-product-design-lives-here.md) — from
  2026-11-29 the agent's design lives in `agent/docs`: invariant 1
  (outside application), the Uploader from the protocol's model, the
  product's terms from talos-config (Parent renamed Agent backend);
  talos ADR-0035/0036/0037/0043 linked as history. _Accepted
  2026-11-29._

Decisions that shaped the product before this scope existed are
talos-config ADRs, linked from 0001 and not copied. The decision that
made the product its own module is protocol-scope
[ADR-0013](../../../../docs/technical/adrs/0013-the-agent-product-is-an-outside-application-module.md).
