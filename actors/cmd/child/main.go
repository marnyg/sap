//go:build iroh

// Command child is the v0 spawned actor (protocol ADR-0008/0009,
// 0bc.4.5): the process a provisioner's driver starts from the image
// a parent named. It takes no flags — a container gets its whole
// world from the environment the driver set:
//
//	SAP_INTRO   the intro, verbatim (driver.ParamsEnv): parent id, the
//	            parent's reach-me-at, the birth consent, the nonce
//	SAP_RELAY   home relay URL; default: the first iroh:relay= in the
//	            parent's reach-me-at — a child homes where its parent
//	            is homed, so the two meet at one relay server. When
//	            the intro carries a relay birth link (protocol
//	            ADR-0012) the same URL is where the relay's gate is:
//	            the child presents that link there before it binds,
//	            and its own relay chain after birth and on every beat
//	SAP_BEAT    renewal interval (Go duration); default child.DefaultBeat
//	SAP_LOG     iroh log level: trace|debug|info|warn (off by default)
//
// The key is minted here, in memory, and never written: a spawned
// actor's identity exists only on its own compute (invariant 13). It
// binds iroh under that key, publishes its reach-me-at, knocks on
// P#birth (spawn.Born), then beats (actors/child.Run) until the
// renewal edge to the parent lapses — exit 0, its lease is the
// provisioner's to sweep — or the platform stops it (SIGTERM: exit 0).
// It serves #ping and nothing else: the generic child, what the
// protocol instrument (cmd/spawn) rents. An application's child wires
// its own facets in through child.Options.OnGrants — the agent
// module's agent/cmd/child is one (ADR-0013).
package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/marnyg/sap/actors/boot"
	"github.com/marnyg/sap/actors/child"
	"github.com/marnyg/sap/actors/driver"
	"github.com/marnyg/sap/actors/relaygate"
	irohtransport "github.com/marnyg/sap/iroh-transport"
	"github.com/marnyg/sap/protocol/cert"
	"github.com/marnyg/sap/protocol/spawn"
)

func main() {
	boot.Logging()

	raw := os.Getenv(driver.ParamsEnv)
	if raw == "" {
		log.Fatalf("%s is not set: nothing to be born from", driver.ParamsEnv)
	}
	in, err := spawn.DecodeIntro([]byte(raw))
	if err != nil {
		log.Fatal(err)
	}
	relay := os.Getenv("SAP_RELAY")
	if relay == "" {
		relay = homeOf(in)
	}
	beat := child.DefaultBeat
	if s := os.Getenv("SAP_BEAT"); s != "" {
		if beat, err = time.ParseDuration(s); err != nil {
			log.Fatalf("SAP_BEAT: %v", err)
		}
	}
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// A gated relay (ADR-0012): nothing below can reach anyone until
	// the relay admits this key, so the intro's link is presented
	// first — and waited on, for as long as it is valid, if the gate
	// is briefly unreachable.
	var present func(context.Context, []cert.Cert) error
	if in.Relay != nil {
		if err := spawn.CheckIntro(in, time.Now().Unix()); err != nil {
			log.Fatal(err)
		}
		if relay == "" {
			log.Fatal("the intro names a gated relay but no relay URL: set SAP_RELAY")
		}
		gate := in.Relay.Cav.Target[0]
		present = relaygate.Presenter(&http.Client{Timeout: 15 * time.Second}, relay, gate, cert.NewEdSigner(priv).ActorID())
		pctx, cancel := context.WithDeadline(ctx, time.Unix(in.Relay.Exp, 0))
		err := relaygate.PresentUntil(pctx, present, []cert.Cert{*in.Relay}, 2*time.Second)
		cancel()
		if err != nil {
			log.Fatalf("relay gate %s at %s: %v", gate, relay, err)
		}
		slog.Info("child: admitted to the relay on the intro's link", "gate", gate, "until", in.Relay.Exp)
	}
	a, ep, err := boot.Actor(priv, relay, "", nil, in.Relay != nil)
	if err != nil {
		log.Fatal(err)
	}
	defer ep.Close()
	slog.Info("child: up", "id", a.ID(), "parent", in.Parent, "relay", relay, "beat", beat)

	listen := make(chan error, 1)
	go func() { listen <- a.Listen(ctx) }()

	err = child.Run(ctx, a, in, child.Options{Beat: beat, Present: present})
	stop()
	<-listen
	switch {
	case err == nil, errors.Is(err, child.ErrLapsed), errors.Is(err, context.Canceled):
		slog.Info("child: exit", "why", err)
	default:
		log.Fatal(err)
	}
}

// homeOf is the first iroh relay the parent's reach-me-at names, or
// "" (relay-less: direct addresses only, which across NATs is
// nothing — SAP_RELAY then).
func homeOf(in spawn.Intro) string {
	for _, e := range in.Location.Cav.Endpoints {
		if v, ok := strings.CutPrefix(e, irohtransport.TagRelay); ok && v != "" {
			return v
		}
	}
	return ""
}
