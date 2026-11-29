# agent/: the agent product, its own Go module on sap's exported
# packages (ADR-0013). Same shape as actors/nix/default.nix: the
# binaries bind iroh and sit behind build tag `iroh`, so this is the
# only place they get compiled and tested.
#
#   nix build .#agent-bin            — host build: bin/{parent,sap,child,agent-spawn};
#                                      checkPhase = go test ./... -tags iroh -race
#   nix build .#agent-static         — pkgsStatic (musl) + -extldflags -static:
#                                      what the agent images ship. Linux only.
#   nix build .#agent-child-image    — pi + the agent child (agent/sandbox/image.nix)
#   nix build .#agent-parent-image   — the parent alone (agent/image.nix)
{ pkgs, lib, self }:
let
  # go.mod `replace`s ../actors, ../protocol, ../iroh-transport and
  # ../iroh-go, so the source root is the repo and modRoot points here.
  # Every replaced tree is in the vendor FOD: touching any of them can
  # move vendorHash below (the recipe is on actors/nix/default.nix).
  src = lib.fileset.toSource {
    root = ../..;
    fileset = lib.fileset.unions [
      ../go.mod
      ../go.sum
      (lib.fileset.fileFilter (f: f.hasExt "go") ../.)
      ../parent/ui # go:embed: the parent's templates, JS and CSS
      ../../actors/go.mod
      ../../actors/go.sum
      (lib.fileset.fileFilter (f: f.hasExt "go") ../../actors)
      ../../protocol/go.mod
      ../../protocol/go.sum
      (lib.fileset.fileFilter (f: f.hasExt "go") ../../protocol)
      ../../iroh-transport/go.mod
      ../../iroh-transport/go.sum
      (lib.fileset.fileFilter (f: f.hasExt "go") ../../iroh-transport)
      ../../iroh-go/go.mod
      ../../iroh-go/iroh
    ];
  };

  mk = { pkgs', irohGo', static ? false }:
    pkgs'.buildGo126Module {
      pname = "sap-agent";
      version = "0.1.0";
      inherit src;
      modRoot = "agent";
      # vendorHash: see the canonical note on config-server/nix/default.nix
      # (git add first; FOD drift after touching a replaced tree; the
      # two-step --rebuild check). The pre-push hook covers this module.
      vendorHash = "sha256-UUr2JRB4uYw+NbCIjBMmWR2NfXcr+cjawMCweFlbk5M=";
      tags = [ "iroh" ];
      env.CGO_ENABLED = 1;
      env.CGO_LDFLAGS = irohGo'.cgoLdflags;
      # Keep iroh-ffi out of the vendor FOD's inputs (config-server's note).
      overrideModAttrs = prev: {
        env = (prev.env or { }) // { CGO_LDFLAGS = ""; };
      };
      ldflags = [ "-s" "-w" ] ++ lib.optionals static [ "-linkmode" "external" "-extldflags" "-static" ];
      checkFlags = [ "-count=1" ] ++ lib.optionals (!static) [ "-race" ];
      preCheck = ''
        export GOCACHE=$TMPDIR/gocache-check
      '';
      meta.description = "the agent product on sap: parent, sap CLI, agent child and agent-spawn binaries";
    };

  irohGo = import ../../iroh-go/nix { inherit pkgs lib self; };
  irohGoStatic = import ../../iroh-go/nix { pkgs = pkgs.pkgsStatic; inherit lib self; };
in
{
  bin = mk { pkgs' = pkgs; irohGo' = irohGo; };
  static = mk { pkgs' = pkgs.pkgsStatic; irohGo' = irohGoStatic; static = true; };
}
