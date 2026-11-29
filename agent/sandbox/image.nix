# The agent-child image (ADR-0013; was sandbox-agent, built from
# actors/sandbox): pi + the agent child (agent/cmd/child), and nothing
# a child does not use. A consumer that wants other ways to run pi
# layers them on top — talos-config's agent-run image (its
# k8s/apps/sandbox/image.nix: batch `pi -p` and interactive tmux) is
# built `fromImage` this one; those modes lived here until
# talos-config-oke7.
#
# The pod is a lease a provisioner's driver started (driver.ParamsEnv,
# SAP_INTRO set). The entrypoint execs /usr/local/bin/child, which
# knocks on the parent's #birth, beats, and serves #task/#steer/#abort
# by running `pi --mode rpc` in /workspace and streaming its records up
# the parent's agent-events facet (agent/child). A #task that names a
# repo is cloned under /workspace and the result pushed as a branch +
# PR by the child itself: FORGEJO_URL/TOKEN arrive by the driver's
# outfit like OPENROUTER_API_KEY (never the intro) and are scrubbed
# before pi starts.
#
#   AGENT_MODEL         pi model id under the openrouter provider,
#                       default anthropic/claude-sonnet-4.6; becomes
#                       SAP_PI_ARGS unless that is set
#   OPENROUTER_API_KEY  from the outfit; pi reads it
#
# `pi` is pkgs.pi-coding-agent from its own nixpkgs pin (flake input
# `nixpkgs-pi`): bumping pi alone is `nix flake update nixpkgs-pi`.
#
# A driver-started child pod has no volumes (storage on the lease is
# 264f), so the image ships /workspace and /tmp mode 1777: the writes
# land in the container's own layer, which dies with the pod. A
# consumer that mounts emptyDirs there (and a read-only root) works
# the same. /etc/passwd names uid 65534 so git and node can resolve
# the user.
#
# Layers (talos-config-9g6m): pi's closure (node, the bulk) and the
# tools' closure sit in their own layers below the image layer, so a
# rebuild that changes only the child binary or the entrypoint re-pulls
# megabytes, not the whole ~450 MB — a fresh digest used to cost every
# node ~45 s of image pull on its first birth (2026-10-18). A layer
# changes only when what it holds does: pi on a `nixpkgs-pi` bump, the
# tools on a nixpkgs bump.
# x86_64-linux only; from a laptop:
#
#   agent/sandbox/build.sh      # HUB_BUILDER=mar@nixos: build, push ghcr.io/marnyg/agent-child:<rev>
{ pkgs, lib, self, nix2container, pi, agent }:
let
  entrypoint = pkgs.writeShellApplication {
    name = "agent-entrypoint";
    runtimeInputs = [ pkgs.coreutils ];
    text = ''
      # pi's provider/model ride SAP_PI_ARGS (comma-separated,
      # agent/cmd/child); the workspace is HOME.
      export HOME=''${HOME:-/workspace}
      mkdir -p "$HOME"
      cd "$HOME"
      export SAP_PI_ARGS="''${SAP_PI_ARGS:---provider,openrouter,--model,''${AGENT_MODEL:-anthropic/claude-sonnet-4.6}}"
      export SAP_WORKDIR="''${SAP_WORKDIR:-$HOME}"
      exec /usr/local/bin/child
    '';
  };
  root = pkgs.runCommand "agent-child-root" { } ''
    mkdir -p $out/usr/local/bin $out/etc
    ln -s ${entrypoint}/bin/agent-entrypoint $out/usr/local/bin/agent-entrypoint
    ln -s ${agent}/bin/child $out/usr/local/bin/child
    echo 'nobody:x:65534:65534:nobody:/workspace:/bin/bash' > $out/etc/passwd
    echo 'nobody:x:65534:' > $out/etc/group
  '';
  # Their own copyToRoot entry: nix2container's perms refuse a tree
  # that shares a directory (/etc) with another entry.
  scratch = pkgs.runCommand "agent-child-scratch" { } ''
    mkdir -p $out/workspace $out/tmp
  '';
  # /bin: what pi's tools and the agent's own commands expect to find
  # (bash provides /bin/sh).
  env = pkgs.buildEnv {
    name = "agent-child-env";
    pathsToLink = [ "/bin" ];
    paths = with pkgs; [
      bash
      coreutils
      findutils
      gnugrep
      gnused
      gawk
      diffutils
      git
      ripgrep
      fd
      curl
      jq
      less
      procps
      pi
    ];
  };
  # The stable bulk, bottom to top: pi (node + the agent), then the
  # tools minus whatever pi's layers already carry. Popularity-split
  # inside each so a single changed dependency re-pulls little.
  piLayer = nix2container.buildLayer { deps = [ pi ]; maxLayers = 16; };
  toolsLayer = nix2container.buildLayer { deps = [ env ]; layers = [ piLayer ]; maxLayers = 16; };
in
nix2container.buildImage {
  name = "ghcr.io/marnyg/agent-child";
  tag = self.shortRev or self.dirtyShortRev or "dev";
  layers = [ piLayer toolsLayer ];
  # What is left for the image's own layer: the entrypoint, the child
  # binary, /etc, the scratch dirs, the CA bundle.
  copyToRoot = [ pkgs.cacert root scratch env ];
  # Writable by uid 65534 when no volume covers them (a child pod).
  # The regex sees the STORE path (…-agent-child-scratch/tmp), not
  # the path in the image.
  perms = [
    { path = scratch; regex = "/(workspace|tmp)$"; mode = "1777"; }
  ];
  config = {
    Entrypoint = [ "/usr/local/bin/agent-entrypoint" ];
    Env = [
      "PATH=/usr/local/bin:/bin"
      "SSL_CERT_FILE=/etc/ssl/certs/ca-bundle.crt"
      "HOME=/workspace"
      "SHELL=/bin/bash"
    ];
    User = "65534:65534";
    WorkingDir = "/workspace";
  };
}
