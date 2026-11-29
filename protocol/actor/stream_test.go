package actor

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/marnyg/sap/protocol/cert"
)

// Chain-on-connect in the protocol (ADR-0013 step 1, sap-5m0): the
// preamble wire format and (*Actor).AdmitStream.

const facetEvents = "agent-events"

// streamRig is a receiver actor (no transport: AdmitStream needs none)
// on a fixed local clock.
func streamRig(t *testing.T) (*Actor, cert.EdSigner) {
	t.Helper()
	s := newSigner(t)
	a := New(s, nil)
	a.Clock = func() int64 { return t0 }
	return a, s
}

func TestPreambleRoundTripStrict(t *testing.T) {
	r, rs := streamRig(t)
	peer := newSigner(t)
	g := issue(t, rs, string(peer.ActorID()), []cert.ActorID{r.ID()}, []string{facetEvents}, false, t0, t0+60)
	sa := speakAs(t, peer, newSigner(t).ActorID(), []string{string(cert.VerbInvoke)}, t0, t0+60)

	raw, err := EncodePreamble([]cert.Cert{g}, []cert.Cert{sa})
	if err != nil {
		t.Fatal(err)
	}
	chain, held, err := DecodePreamble(raw)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(chain) != 1 || len(held) != 1 || string(chain[0].Sig) != string(g.Sig) || string(held[0].Sig) != string(sa.Sig) {
		t.Fatalf("round trip lost certs: chain %d speak_as %d", len(chain), len(held))
	}
	// Empty speak-as is sent as [] — the general VerifyChain call.
	raw, _ = EncodePreamble([]cert.Cert{g}, nil)
	var p map[string]json.RawMessage
	if err := json.Unmarshal(raw, &p); err != nil || string(p["speak_as"]) != "[]" {
		t.Fatalf("empty speak_as on the wire = %s (%v)", p["speak_as"], err)
	}

	for name, bad := range map[string]string{
		"unknown field": `{"chain":[],"speak_as":[],"extra":1}`,
		"not json":      `{"chain":`,
		"bad cert":      `{"chain":[{"iss":"nope"}],"speak_as":[]}`,
		"bad speak_as":  `{"chain":[],"speak_as":[42]}`,
	} {
		if _, _, err := DecodePreamble([]byte(bad)); !errors.Is(err, ErrPreamble) {
			t.Errorf("%s: err = %v, want ErrPreamble", name, err)
		}
		// AdmitStream surfaces the same sentinel, never ErrNotAuthorized.
		if err := r.AdmitStream(peer.ActorID(), facetEvents, []byte(bad)); !errors.Is(err, ErrPreamble) || errors.Is(err, ErrNotAuthorized) {
			t.Errorf("%s: AdmitStream err = %v, want ErrPreamble only", name, err)
		}
	}
}

func TestAdmitStreamAdmitsAndFeedsMark(t *testing.T) {
	r, rs := streamRig(t)
	peer := newSigner(t)
	// The receiver's own consent, issued "in the future" relative to its
	// local clock: admitting must raise the mark to its iat (invariant 9).
	iat := t0 + 30
	consent := issue(t, rs, string(peer.ActorID()), []cert.ActorID{r.ID()}, []string{facetEvents}, false, iat, iat+600)
	r.Hold([]cert.Cert{consent}, nil)
	if lw := r.LowWater(); lw >= iat {
		t.Fatalf("mark %d already at the consent's iat", lw)
	}

	pre, err := EncodePreamble([]cert.Cert{consent}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.AdmitStream(peer.ActorID(), facetEvents, pre); err != nil {
		t.Fatalf("admit: %v", err)
	}
	if lw := r.LowWater(); lw != iat {
		t.Fatalf("mark = %d, want the consent's iat %d", lw, iat)
	}
	// An empty chain is legal too: the consented peer binds as its aud.
	pre, _ = EncodePreamble(nil, nil)
	if err := r.AdmitStream(peer.ActorID(), facetEvents, pre); err != nil {
		t.Fatalf("admit empty chain: %v", err)
	}
}

func TestAdmitStreamRefuses(t *testing.T) {
	r, rs := streamRig(t)
	peer, other := newSigner(t), newSigner(t)
	consent := issue(t, rs, string(peer.ActorID()), []cert.ActorID{r.ID()}, []string{facetEvents}, false, t0, t0+600)
	r.Hold([]cert.Cert{consent}, nil)

	// A link issued by a stranger: the mark still observes the rooted
	// consent on the refusal path (Observe on BOTH outcomes).
	r2, rs2 := streamRig(t)
	iat := t0 + 40
	c2 := issue(t, rs2, string(peer.ActorID()), []cert.ActorID{r2.ID()}, []string{facetEvents}, true, iat, iat+600)
	r2.Hold([]cert.Cert{c2}, nil)
	forged := issue(t, other, string(other.ActorID()), []cert.ActorID{r2.ID()}, []string{facetEvents}, false, iat, iat+600)
	pre, _ := EncodePreamble([]cert.Cert{c2, forged}, nil)
	if err := r2.AdmitStream(other.ActorID(), facetEvents, pre); !errors.Is(err, ErrNotAuthorized) || !errors.Is(err, cert.ErrChainLinkage) {
		t.Fatalf("wrong signer link: err = %v, want ErrNotAuthorized ∧ ErrChainLinkage", err)
	}
	if lw := r2.LowWater(); lw != iat {
		t.Fatalf("refusal did not feed the mark: lw = %d, want %d", lw, iat)
	}

	pre, _ = EncodePreamble([]cert.Cert{consent}, nil)
	for name, tc := range map[string]struct {
		peer  cert.ActorID
		facet string
		want  error
	}{
		"wrong peer":  {other.ActorID(), facetEvents, cert.ErrAudUnbound},
		"wrong facet": {peer.ActorID(), "other-facet", cert.ErrFacetMismatch},
	} {
		err := r.AdmitStream(tc.peer, tc.facet, pre)
		if !errors.Is(err, ErrNotAuthorized) || !errors.Is(err, tc.want) || errors.Is(err, ErrPreamble) {
			t.Errorf("%s: err = %v, want ErrNotAuthorized ∧ %v", name, err, tc.want)
		}
	}

	// The verb is Verbs[facet]: a facet bound to publish is not
	// admitted by an invoke consent (the envelope path's rule).
	r.Verbs[facetEvents] = cert.VerbPublish
	if err := r.AdmitStream(peer.ActorID(), facetEvents, pre); !errors.Is(err, ErrNotAuthorized) {
		t.Fatalf("invoke consent admitted a publish-bound facet: %v", err)
	}
}

// TestAdmitStreamResolvesPins is the reason AdmitStream exists
// (sap-5m0, ADR-0011): a stream facet judges a pinned identity exactly
// as the envelope path does. The receiver consents to identity OLD
// (delegable); OLD rotates its root to NEW. A link signed by NEW reaches
// the consent only through the held pin, and once the rotation is held
// the old root's link is dead.
func TestAdmitStreamResolvesPins(t *testing.T) {
	r, rs := streamRig(t)
	oldK, newK, peer := newSigner(t), newSigner(t), newSigner(t)
	oldID, newID := oldK.ActorID(), newK.ActorID()

	consent := issue(t, rs, string(oldID), []cert.ActorID{r.ID()}, []string{facetEvents}, true, t0, t0+600)
	r.Hold([]cert.Cert{consent}, nil)
	link := func(s cert.Signer) []byte {
		t.Helper()
		l := issue(t, s, string(peer.ActorID()), []cert.ActorID{r.ID()}, []string{facetEvents}, false, t0, t0+600)
		pre, err := EncodePreamble([]cert.Cert{consent, l}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return pre
	}
	byOld, byNew := link(oldK), link(newK)

	// Legacy-EOA pin: the identity IS its epoch-0 root and sole guardian.
	p0 := cert.Policy{Root: oldID, Guardians: []cert.ActorID{oldID}, K: 1}
	p1 := cert.Policy{Root: newID, Guardians: []cert.ActorID{newID}, K: 1}
	rc, err := cert.Sign(cert.Cert{Aud: string(oldID), Can: cert.VerbRotateRoot,
		Cav: cert.Caveats{Epoch: 1, Prev: p0.Hash(), Policy: &p1}, Iat: t0, Exp: t0 + 60}, oldK)
	if err != nil {
		t.Fatal(err)
	}
	rot, err := cert.AssembleRotation(oldID, p0, 1, []cert.Cert{rc}, t0)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	pin := cert.NewPin(oldID, p0)
	r.HoldPins([]*cert.Pin{pin})

	// Trivial pin: verdicts are today's — old admits, new is a stranger.
	if err := r.AdmitStream(peer.ActorID(), facetEvents, byOld); err != nil {
		t.Fatalf("trivial pin: old root refused: %v", err)
	}
	if err := r.AdmitStream(peer.ActorID(), facetEvents, byNew); !errors.Is(err, cert.ErrChainLinkage) {
		t.Fatalf("trivial pin: new root err = %v, want ErrChainLinkage", err)
	}

	// The rotation is held: NEW resolves to OLD through the pin; OLD dies.
	if err := pin.Hold(rot); err != nil {
		t.Fatalf("hold rotation: %v", err)
	}
	if err := r.AdmitStream(peer.ActorID(), facetEvents, byNew); err != nil {
		t.Fatalf("rotated pin: new root refused: %v", err)
	}
	if err := r.AdmitStream(peer.ActorID(), facetEvents, byOld); !errors.Is(err, ErrNotAuthorized) || !errors.Is(err, cert.ErrChainLinkage) {
		t.Fatalf("rotated pin: old root err = %v, want ErrChainLinkage", err)
	}

	// The pre-fix rule (a Receiver without Pins, what parent.Admit and
	// cmd/spawn assembled) gets both verdicts wrong — the regression
	// this test pins.
	consents, held := r.Authority()
	noPins := cert.Receiver{ID: r.ID(), Consents: consents, SpeakAs: held}
	for name, pre := range map[string][]byte{"old": byOld, "new": byNew} {
		chain, sa, _ := DecodePreamble(pre)
		_, _, err := cert.VerifyChain(noPins, cert.VerbInvoke, chain, sa, peer.ActorID(), facetEvents, r.Now())
		if (name == "old") != (err == nil) {
			t.Fatalf("pin-less control: %s err = %v", name, err)
		}
	}
}
