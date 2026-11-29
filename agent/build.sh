#!/usr/bin/env bash
# Build the agent-parent image (agent/image.nix, x86_64-linux) and push
# it to ghcr.io/marnyg/agent-parent:<rev> — scripts/ghcr-push.sh does
# the work.
#
#   HUB_BUILDER=mar@nixos agent/build.sh   # build + push on the box
#   agent/build.sh                          # on a linux host
#
# Pin the printed image@digest in the consumer's parent Deployment
# (today talos-config's k8s/apps/sap-parent, which ran the sap-actors
# image with `--entrypoint parent` before ADR-0013).
set -euo pipefail
exec "$(git rev-parse --show-toplevel)/scripts/ghcr-push.sh" .#packages.x86_64-linux.agent-parent-image marnyg/agent-parent
