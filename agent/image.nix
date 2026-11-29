# The agent-parent image (ADR-0013): the agent's parent alone — pi's
# ~450 MB closure never ships with it (that is the agent-child image,
# agent/sandbox/image.nix). Before ADR-0013 the parent rode the
# sap-actors image as `--entrypoint parent`. Built by nix like
# actors/image.nix: the binary is cgo against libiroh_ffi. x86_64-linux
# only; from a laptop:
#
#   agent/build.sh         # HUB_BUILDER=mar@nixos: build, push ghcr.io/marnyg/agent-parent:<rev>
#
# What is in it:
#   /usr/local/bin/parent         static musl, -tags iroh (agent/cmd/parent)
#   /etc/ssl/certs/…              a CA bundle (the relay and the OIDC
#                                 issuer may be web-PKI HTTPS)
#   /var/lib/sap-parent           the parent's state (key, store, cookie key)
{ pkgs, lib, self, nix2container, agent }:
let
  root = pkgs.runCommand "agent-parent-root" { } ''
    mkdir -p $out/usr/local/bin $out/var/lib/sap-parent $out/tmp
    ln -s ${agent}/bin/parent $out/usr/local/bin/parent
  '';
in
nix2container.buildImage {
  name = "ghcr.io/marnyg/agent-parent";
  tag = self.shortRev or self.dirtyShortRev or "dev";
  copyToRoot = [ pkgs.cacert root ];
  config = {
    Entrypoint = [ "/usr/local/bin/parent" ];
    Env = [
      "PATH=/usr/local/bin"
      "SSL_CERT_FILE=/etc/ssl/certs/ca-bundle.crt"
    ];
    User = "65534:65534";
  };
}
