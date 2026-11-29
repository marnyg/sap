#!/usr/bin/env bash
# Build the agent-child image (agent/sandbox/image.nix, x86_64-linux;
# was sandbox-agent before ADR-0013) and push it to
# ghcr.io/marnyg/agent-child:<rev> — scripts/ghcr-push.sh does the work.
#
#   HUB_BUILDER=mar@nixos agent/sandbox/build.sh   # build + push on the box
#   agent/sandbox/build.sh                          # on a linux host
#
# Where it runs is a consumer's business: today talos-config's cluster
# (sap-provisioner, sap-parent), where the digest is pinned by hand in
# TWO places, and the k8s driver keys the outfit on the exact image
# string — so the sap-provisioner -outfit key and the sap-parent -image
# must be byte-identical, or the child boots keyless. talos-config's
# agent-run image (k8s/apps/sandbox) is built fromImage this one via
# its flake input `sap`: move that pin and rebuild it too. After the
# push this prints the two lines to paste. The package must be public
# for the nodes to pull it (no pull secret in the Job).
set -euo pipefail
repo=marnyg/agent-child
out=$("$(git rev-parse --show-toplevel)/scripts/ghcr-push.sh" .#packages.x86_64-linux.agent-child-image "$repo" | tee /dev/stderr)

# ghcr-push.sh ends with `image: ghcr.io/<repo>@sha256:…`; the two
# pins are that one string (no tag: both must be byte-identical).
digest=$(sed -n "s|^image: ghcr.io/$repo@||p" <<<"$out" | tail -n1)
[ -n "$digest" ] || { echo "could not parse the digest from ghcr-push.sh output" >&2; exit 1; }

cat <<EOF

pin these two lines in talos-config (same digest):
  k8s/apps/sap-provisioner/deployment.yaml    - -outfit=ghcr.io/$repo@$digest=openrouter,forgejo-agent
  k8s/apps/sap-parent/deployment.yaml         - -image=ghcr.io/$repo@$digest
then: nix flake update sap; k8s/apps/sandbox/build.sh; pin agent.yaml
EOF
