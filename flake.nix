# sap — the sovereign-actor protocol and its runnable side.
#
#   protocol/        the protocol, C-free (certs, envelopes, the actor runtime)
#   iroh-go/         the in-house iroh binding (iroh-ffi → uniffi-bindgen-go)
#   iroh-transport/  the protocol's Transport over iroh
#   actors/          drivers, the generic child, the relay gate, the
#                    binaries (behind build tag iroh) and the sap-actors image
#   actors/net/      the protocol network's fly app (lighthouse + gated relay)
#   agent/           the agent product, its own module on sap's exported
#                    packages (ADR-0013): parent, agent child, images
#
# Consumers (talos-config's hub is one) take this flake as an input for
# the native pieces — iroh-ffi-static to link iroh-go against, the
# iroh-relay binary — and require the Go modules by tag
# (github.com/marnyg/sap/<module> <module>/vX.Y.Z).
#
#   nix build .#protocol-tests       go test ./... under protocol/ (C-free)
#   nix build .#iroh-go              libiroh_ffi + the generated binding, drift-checked
#   nix build .#iroh-go-smoke        the binding's direct + relay smoke
#   nix build .#iroh-transport       its suite against a local relay, -race
#   nix build .#actors-bin           the binaries; checkPhase = the tagged suite
#   nix build .#actors-image         ghcr.io/marnyg/sap-actors      (actors/build.sh)
#   nix build .#agent-bin            the agent's binaries; checkPhase = its tagged suite
#   nix build .#agent-child-image    ghcr.io/marnyg/agent-child     (agent/sandbox/build.sh)
#   nix build .#agent-parent-image   ghcr.io/marnyg/agent-parent    (agent/build.sh)
#   nix build .#sandbox-agent-image  alias of agent-child-image (the pre-ADR-0013 attr)
#   nix build .#net-image            registry.fly.io/marnyg-sap-net (actors/net/deploy.sh)
#   nix run   .#iroh-go-regen        regenerate iroh-go/iroh after a pin bump
{
  description = "sap — the sovereign-actor protocol and its runnable side";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";
    # pi-coding-agent for the agent-child image: rides its own lock
    # entry so bumping pi does not drag every Go/Rust build along.
    nixpkgs-pi.url = "github:nixos/nixpkgs/nixos-unstable";
    nix2container.url = "github:nlewo/nix2container";
    nix2container.inputs.nixpkgs.follows = "nixpkgs";
  };

  outputs = { self, nixpkgs, nixpkgs-pi, nix2container }:
    let
      lib = nixpkgs.lib;
      systems = [ "x86_64-linux" "aarch64-linux" "aarch64-darwin" "x86_64-darwin" ];
      forAll = f: lib.genAttrs systems (system: f system nixpkgs.legacyPackages.${system});
    in
    {
      packages = forAll (system: pkgs:
        let
          irohGo = import ./iroh-go/nix { inherit pkgs lib self; };
          irohTransport = import ./iroh-transport/nix { inherit pkgs lib self; };
          actors = import ./actors/nix { inherit pkgs lib self; };
          agent = import ./agent/nix { inherit pkgs lib self; };
          n2c = nix2container.packages.${system}.nix2container;
          protocolTests = pkgs.buildGo126Module {
            pname = "sap-protocol-tests";
            version = "0.1.0";
            src = lib.fileset.toSource {
              root = ./protocol;
              fileset = lib.fileset.unions [ ./protocol/go.mod ./protocol/go.sum (lib.fileset.fileFilter (f: f.hasExt "go") ./protocol) ];
            };
            vendorHash = "sha256-eF7b31MjzPZf836NCpG55Gz3R3+z4JToYLce31iMt/8=";
            env.CGO_ENABLED = 1;
            checkFlags = [ "-count=1" "-race" ];
            doCheck = true;
            # A library: the build is the test run.
            installPhase = "mkdir -p $out && touch $out/ok";
          };
        in
        {
          protocol-tests = protocolTests;
          iroh-go = irohGo.iroh-go;
          iroh-go-smoke = irohGo.smoke;
          iroh-ffi = irohGo.iroh-ffi;
          # static-only lib dir to link iroh-go against:
          #   CGO_LDFLAGS="-L$(nix build .#iroh-ffi-static --print-out-paths)/lib"
          iroh-ffi-static = irohGo.iroh-ffi-static;
          iroh-relay = irohGo.iroh-relay;
          uniffi-bindgen-go = irohGo.uniffi-bindgen-go;
          iroh-transport = irohTransport.tests;
          actors-bin = actors.bin;
          agent-bin = agent.bin;
        } // lib.optionalAttrs pkgs.stdenv.isLinux {
          iroh-transport-static = irohTransport.static;
          actors-static = actors.static;
          agent-static = agent.static;
          # For a consumer's fully static (musl) build — the talos hub's
          # fly image: libiroh_ffi for musl, and the relay it ships as a
          # child, both from the same pin as the binding.
          iroh-ffi-static-musl = (import ./iroh-go/nix { pkgs = pkgs.pkgsStatic; inherit lib self; }).iroh-ffi-static;
          iroh-relay-static = actors.irohRelayStatic;
          actors-image = import ./actors/image.nix {
            inherit pkgs lib self;
            nix2container = n2c;
            actors = actors.static;
          };
          net-image = import ./actors/net/image.nix {
            inherit pkgs lib self;
            nix2container = n2c;
            actors = actors.static;
            irohRelay = actors.irohRelayStatic;
          };
          agent-child-image = import ./agent/sandbox/image.nix {
            inherit pkgs lib self;
            nix2container = n2c;
            pi = nixpkgs-pi.legacyPackages.${system}.pi-coding-agent;
            agent = agent.static;
          };
          agent-parent-image = import ./agent/image.nix {
            inherit pkgs lib self;
            nix2container = n2c;
            agent = agent.static;
          };
          # The pre-ADR-0013 name, so a consumer pinned to it still
          # evaluates; drop once talos-config moves (talos-config-oke7).
          sandbox-agent-image = self.packages.${system}.agent-child-image;
        });

      apps = forAll (system: pkgs:
        let irohGo = import ./iroh-go/nix { inherit pkgs lib self; }; in {
          iroh-go-regen = {
            type = "app";
            program = "${irohGo.regen}/bin/iroh-go-regen";
            meta.description = "Regenerate the iroh-go/iroh Go binding from iroh-ffi via uniffi-bindgen-go";
          };
        });

      formatter = forAll (system: pkgs: pkgs.nixpkgs-fmt);
    };
}
