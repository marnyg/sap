package conformance

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/marnyg/sap/protocol/cert"
)

// Chain verdict vectors (docs/spec/02-verification.md § Vectors). One
// case = the receiver's own state, what the caller presented, the
// operation (verb, facet, signer, now), and the expected verdict.

type pinJSON struct {
	Address   string         `json:"address"`
	Policy0   policyJSON     `json:"policy0"`
	Rotations []rotationJSON `json:"rotations"`
}

type rotationJSON struct {
	Epoch int64             `json:"epoch"`
	Prev  policyJSON        `json:"prev"`
	Certs []json.RawMessage `json:"certs"`
}

type receiverJSON struct {
	ID       string            `json:"id"`
	Consents []json.RawMessage `json:"consents"`
	SpeakAs  []json.RawMessage `json:"speak_as"`
	Pins     []pinJSON         `json:"pins"`
}

type effJSON struct {
	Aud       string   `json:"aud"`
	Target    []string `json:"target"`
	Facet     []string `json:"facet"`
	Postage   string   `json:"postage"`
	Delegable bool     `json:"delegable"`
	Exp       int64    `json:"exp"`
}

type chainExpect struct {
	OK bool `json:"ok"`
	// Error is the reference's rejection, informative (spec 02 §
	// Errors); the verdict is OK alone.
	Error string   `json:"error,omitempty"`
	Eff   *effJSON `json:"eff,omitempty"`
	// MarkBound: after this check the verifier's low-water mark MUST
	// NOT exceed it (starting from 0). The reference reaches it exactly.
	MarkBound int64 `json:"mark_bound"`
}

type chainCase struct {
	Name     string            `json:"name"`
	Note     string            `json:"note"`
	Receiver receiverJSON      `json:"receiver"`
	Verb     string            `json:"verb"`
	Facet    string            `json:"facet"`
	Signer   string            `json:"signer"`
	Now      int64             `json:"now"`
	Chain    []json.RawMessage `json:"chain"`
	SpeakAs  []json.RawMessage `json:"speak_as"`
	Expect   chainExpect       `json:"expect"`
}

type chainFile struct {
	Spec  string      `json:"spec"`
	Note  string      `json:"note"`
	Keys  []keyVec    `json:"keys"`
	Cases []chainCase `json:"cases"`
}

// errorNames maps the informative error names to the reference's
// sentinels. Order matters: the sharper name first.
var errorNames = []struct {
	name string
	err  error
}{
	{"unrooted", cert.ErrChainUnrooted},
	{"verb", cert.ErrChainVerb},
	{"signature", cert.ErrSigMismatch},
	{"linkage", cert.ErrChainLinkage},
	{"not-delegable", cert.ErrNotDelegable},
	{"target", cert.ErrTargetMismatch},
	{"facet", cert.ErrFacetMismatch},
	{"postage-conflict", cert.ErrPostageConflict},
	{"unknown-caveat", cert.ErrUnknownCaveat},
	{"expired", cert.ErrChainExpired},
	{"aud-unbound", cert.ErrAudUnbound},
	{"group-aud", cert.ErrGroupAud},
	{"rotation-not-chain", cert.ErrRotationNotChain},
}

func errorName(err error) string {
	for _, e := range errorNames {
		if errors.Is(err, e.err) {
			return e.name
		}
	}
	return "other: " + err.Error()
}

const now = iat + 3600

// chainKeys are the actors of the chain and rotation vectors.
type chainKeys struct {
	r, bob, carol, dave, stranger, newRoot, wallet, g1, g2 key
}

func newChainKeys() chainKeys {
	return chainKeys{
		r:        edKey("receiver", 0x01),
		bob:      edKey("bob", 0x02),
		carol:    edKey("carol", 0x06),
		dave:     edKey("dave-hot", 0x07),
		stranger: edKey("stranger", 0x08),
		newRoot:  edKey("new-root", 0x09),
		wallet:   ethKey("wallet", 0x03),
		g1:       ethKey("guardian-1", 0x04),
		g2:       edKey("guardian-2", 0x05),
	}
}

func (k chainKeys) all() []keyVec {
	var out []keyVec
	for _, x := range []key{k.r, k.bob, k.carol, k.dave, k.stranger, k.newRoot, k.wallet, k.g1, k.g2} {
		out = append(out, x.vec)
	}
	return out
}

func mustSign(t *testing.T, k key, c cert.Cert) cert.Cert {
	t.Helper()
	if c.Iat == 0 {
		c.Iat = iat
	}
	if c.Exp == 0 {
		c.Exp = exp
	}
	sc, err := cert.Sign(c, k.signer)
	if err != nil {
		t.Fatal(err)
	}
	return sc
}

func raws(t *testing.T, cs ...cert.Cert) []json.RawMessage {
	t.Helper()
	out := []json.RawMessage{}
	for _, c := range cs {
		w, err := cert.Encode(c)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, w)
	}
	return out
}

func ids(ks ...key) []cert.ActorID {
	out := make([]cert.ActorID, len(ks))
	for i, k := range ks {
		out[i] = id(k)
	}
	return out
}

func policyToJSON(p cert.Policy) policyJSON {
	g := make([]string, len(p.Guardians))
	for i, x := range p.Guardians {
		g[i] = string(x)
	}
	return policyJSON{Root: string(p.Root), Guardians: g, K: p.K}
}

func policyFromJSON(p policyJSON) cert.Policy {
	g := make([]cert.ActorID, len(p.Guardians))
	for i, x := range p.Guardians {
		g[i] = cert.ActorID(x)
	}
	return cert.Policy{Root: cert.ActorID(p.Root), Guardians: g, K: p.K}
}

// rotationVote signs one guardian's rotate-root vote.
func rotationVote(t *testing.T, g key, address cert.ActorID, epoch int64, prev, next cert.Policy) cert.Cert {
	t.Helper()
	n := next
	return mustSign(t, g, cert.Cert{Aud: string(address), Can: cert.VerbRotateRoot, Cav: cert.Caveats{Epoch: epoch, Prev: prev.Hash(), Policy: &n}})
}

func genChains(t *testing.T) chainFile {
	t.Helper()
	k := newChainKeys()
	R := id(k.r)
	echo := []string{"#echo"}
	self := []cert.ActorID{R}

	// The receiver's consents and other certs the cases share.
	consentBob := mustSign(t, k.r, cert.Cert{Aud: string(id(k.bob)), Can: cert.VerbInvoke, Cav: cert.Caveats{Target: self, Facet: []string{"#echo", "#ping"}, Delegable: true}})
	consentBobLeaf := mustSign(t, k.r, cert.Cert{Aud: string(id(k.bob)), Can: cert.VerbInvoke, Cav: cert.Caveats{Target: self, Facet: echo}})
	consentWallet := mustSign(t, k.r, cert.Cert{Aud: string(id(k.wallet)), Can: cert.VerbInvoke, Cav: cert.Caveats{Target: self, Facet: echo, Delegable: true}})
	frontdoor := mustSign(t, k.r, cert.Cert{Aud: cert.AudAny, Can: cert.VerbInvoke, Cav: cert.Caveats{Target: self, Facet: []string{"#frontdoor", "#echo"}, Postage: "pow:22"}})
	starNoPostage := mustSign(t, k.r, cert.Cert{Aud: cert.AudAny, Can: cert.VerbInvoke, Cav: cert.Caveats{Target: self, Facet: echo}})
	wildConsent := mustSign(t, k.r, cert.Cert{Aud: string(id(k.bob)), Can: cert.VerbInvoke, Cav: cert.Caveats{Target: []cert.ActorID{cert.TargetAny}, Facet: echo, Delegable: true}})
	relayConsent := mustSign(t, k.r, cert.Cert{Aud: string(id(k.bob)), Can: cert.VerbRelay, Cav: cert.Caveats{Target: self, Facet: echo, Delegable: true}})

	bobToCarol := mustSign(t, k.bob, cert.Cert{Aud: string(id(k.carol)), Can: cert.VerbInvoke, Iat: iat + 60, Cav: cert.Caveats{Target: self, Facet: echo}})
	bobToCarolShort := mustSign(t, k.bob, cert.Cert{Aud: string(id(k.carol)), Can: cert.VerbInvoke, Exp: now + 600, Cav: cert.Caveats{Target: self, Facet: echo}})
	bobToCarolExpired := mustSign(t, k.bob, cert.Cert{Aud: string(id(k.carol)), Can: cert.VerbInvoke, Exp: now, Cav: cert.Caveats{Target: self, Facet: echo}})
	strangerToCarol := mustSign(t, k.stranger, cert.Cert{Aud: string(id(k.carol)), Can: cert.VerbInvoke, Iat: 2000000000, Cav: cert.Caveats{Target: self, Facet: echo}})
	bobToCarolRelay := mustSign(t, k.bob, cert.Cert{Aud: string(id(k.carol)), Can: cert.VerbRelay, Cav: cert.Caveats{Target: self, Facet: echo}})
	bobToCarolWild := mustSign(t, k.bob, cert.Cert{Aud: string(id(k.carol)), Can: cert.VerbInvoke, Cav: cert.Caveats{Target: []cert.ActorID{cert.TargetAny}, Facet: echo}})
	bobToGroup := mustSign(t, k.bob, cert.Cert{Aud: "group:ops", Can: cert.VerbInvoke, Cav: cert.Caveats{Target: self, Facet: echo}})
	bobPostageA := mustSign(t, k.bob, cert.Cert{Aud: string(id(k.carol)), Can: cert.VerbInvoke, Cav: cert.Caveats{Target: self, Facet: echo, Postage: "pow:20"}})
	forged := bobToCarol
	forged.Cav.Facet = []string{"#echo", "#admin"} // signature no longer covers it

	// Speak-as: wallet vouches for its hot key dave.
	walletDave := mustSign(t, k.wallet, cert.Cert{Aud: string(id(k.dave)), Can: cert.VerbSpeakAs, Iat: iat + 120, Cav: cert.Caveats{Verbs: []string{"invoke"}}})
	walletDaveRelayOnly := mustSign(t, k.wallet, cert.Cert{Aud: string(id(k.dave)), Can: cert.VerbSpeakAs, Cav: cert.Caveats{Verbs: []string{"relay"}}})
	walletDaveExpired := mustSign(t, k.wallet, cert.Cert{Aud: string(id(k.dave)), Can: cert.VerbSpeakAs, Exp: now - 1, Cav: cert.Caveats{Verbs: []string{"invoke"}}})
	daveToCarol := mustSign(t, k.dave, cert.Cert{Aud: string(id(k.carol)), Can: cert.VerbInvoke, Cav: cert.Caveats{Target: self, Facet: echo}})

	// Answering for a principal: bob's grant targets wallet; R answers
	// for wallet only through a speak-as wallet→R it HOLDS.
	walletR := mustSign(t, k.wallet, cert.Cert{Aud: string(R), Can: cert.VerbSpeakAs, Cav: cert.Caveats{Verbs: []string{"invoke"}}})
	consentBobForWallet := mustSign(t, k.r, cert.Cert{Aud: string(id(k.bob)), Can: cert.VerbInvoke, Cav: cert.Caveats{Target: []cert.ActorID{id(k.wallet)}, Facet: echo}})

	// Pins: R pins the wallet identity, which rotated its root to newRoot.
	p0 := cert.Policy{Root: id(k.wallet), Guardians: ids(k.g1, k.g2), K: 2}
	p1 := cert.Policy{Root: id(k.newRoot), Guardians: ids(k.g1, k.g2), K: 2}
	rot1 := []cert.Cert{rotationVote(t, k.g1, id(k.wallet), 1, p0, p1), rotationVote(t, k.g2, id(k.wallet), 1, p0, p1)}
	walletPin := pinJSON{Address: string(id(k.wallet)), Policy0: policyToJSON(p0), Rotations: []rotationJSON{{Epoch: 1, Prev: policyToJSON(p0), Certs: raws(t, rot1...)}}}
	trivialPin := pinJSON{Address: string(id(k.wallet)), Policy0: policyToJSON(p0), Rotations: []rotationJSON{}}
	walletToCarol := mustSign(t, k.wallet, cert.Cert{Aud: string(id(k.carol)), Can: cert.VerbInvoke, Cav: cert.Caveats{Target: self, Facet: echo}})
	newRootToCarol := mustSign(t, k.newRoot, cert.Cert{Aud: string(id(k.carol)), Can: cert.VerbInvoke, Cav: cert.Caveats{Target: self, Facet: echo}})

	recv := func(consents []cert.Cert, held []cert.Cert, pins ...pinJSON) receiverJSON {
		if pins == nil {
			pins = []pinJSON{}
		}
		return receiverJSON{ID: string(R), Consents: raws(t, consents...), SpeakAs: raws(t, held...), Pins: pins}
	}

	f := chainFile{
		Spec: "docs/spec/02-verification.md",
		Note: "Generated by protocol/conformance (go test ./conformance -update). Verdict (expect.ok) and mark_bound are normative; expect.error is the reference's, informative.",
		Keys: k.all(),
	}
	add := func(name, note string, rj receiverJSON, verb cert.Verb, facet string, signer key, chain, speakAs []cert.Cert) {
		t.Helper()
		c := chainCase{Name: name, Note: note, Receiver: rj, Verb: string(verb), Facet: facet, Signer: string(id(signer)), Now: now, Chain: raws(t, chain...), SpeakAs: raws(t, speakAs...)}
		c.Expect = runChainCase(t, c)
		f.Cases = append(f.Cases, c)
	}
	inv := cert.VerbInvoke

	add("consent-alone", "the consented actor presents an empty chain and binds as the consent's aud", recv([]cert.Cert{consentBob}, nil), inv, "#echo", k.bob, nil, nil)
	add("consent-presented-is-skipped", "a chain that begins with the root consent itself folds without it", recv([]cert.Cert{consentBob}, nil), inv, "#echo", k.bob, []cert.Cert{consentBob}, nil)
	add("two-links", "consent R→bob (delegable) + bob→carol; effective = intersection, min exp, the last link's aud", recv([]cert.Cert{consentBob}, nil), inv, "#echo", k.carol, []cert.Cert{bobToCarol}, nil)
	add("min-exp", "effective exp is the minimum over the chain", recv([]cert.Cert{consentBob}, nil), inv, "#echo", k.carol, []cert.Cert{bobToCarolShort}, nil)
	add("expired-at-now", "exp == now is expired (exp > now required)", recv([]cert.Cert{consentBob}, nil), inv, "#echo", k.carol, []cert.Cert{bobToCarolExpired}, nil)
	add("not-delegable", "a delegable:false consent admits no following link", recv([]cert.Cert{consentBobLeaf}, nil), inv, "#echo", k.carol, []cert.Cert{bobToCarol}, nil)
	add("linkage", "a link must be signed by (or for) the previous link's aud; a stranger's link roots nothing, and its future iat must not move the mark", recv([]cert.Cert{consentBob}, nil), inv, "#echo", k.carol, []cert.Cert{strangerToCarol}, nil)
	add("forged-link", "a link whose signature does not cover its fields", recv([]cert.Cert{consentBob}, nil), inv, "#echo", k.carol, []cert.Cert{forged}, nil)
	add("facet-mismatch", "the effective facet set must contain the invoked facet", recv([]cert.Cert{consentBob}, nil), inv, "#ping", k.carol, []cert.Cert{bobToCarol}, nil)
	add("signer-unbound", "the last aud must bind the presenting signer", recv([]cert.Cert{consentBob}, nil), inv, "#echo", k.stranger, []cert.Cert{bobToCarol}, nil)
	add("verb-uniform", "every link carries the root consent's verb", recv([]cert.Cert{consentBob}, nil), inv, "#echo", k.carol, []cert.Cert{bobToCarolRelay}, nil)
	add("verb-is-the-receivers", "the receiver names the verb; an invoke consent never roots a relay operation", recv([]cert.Cert{consentBob}, nil), cert.VerbRelay, "#echo", k.bob, nil, nil)
	add("relay-chain", "the same rules under a relay consent", recv([]cert.Cert{relayConsent}, nil), cert.VerbRelay, "#echo", k.carol, []cert.Cert{bobToCarolRelay}, nil)
	add("grant-target-any", "a grant's [\"*\"] target does not narrow: effective target is the consent's", recv([]cert.Cert{consentBob}, nil), inv, "#echo", k.carol, []cert.Cert{bobToCarolWild}, nil)
	add("consent-target-any-roots-nothing", "a consent must name the receiver concretely", recv([]cert.Cert{wildConsent}, nil), inv, "#echo", k.bob, nil, nil)
	add("postage-conflict", "two links setting different postage taint the chain", recv([]cert.Cert{mustSign(t, k.r, cert.Cert{Aud: string(id(k.bob)), Can: inv, Cav: cert.Caveats{Target: self, Facet: echo, Delegable: true, Postage: "pow:22"}})}, nil), inv, "#echo", k.carol, []cert.Cert{bobPostageA}, nil)
	add("postage-monotone", "a link may add postage; it carries to the effective cert", recv([]cert.Cert{consentBob}, nil), inv, "#echo", k.carol, []cert.Cert{bobPostageA}, nil)
	add("frontdoor-stranger", "aud \"*\" with postage binds anyone presenting an empty chain; the stamp is checked by the envelope layer (03)", recv([]cert.Cert{frontdoor}, nil), inv, "#frontdoor", k.stranger, nil, nil)
	add("star-without-postage", "aud \"*\" without postage binds no one", recv([]cert.Cert{starNoPostage}, nil), inv, "#echo", k.stranger, nil, nil)
	add("postage-free-verdict-wins", "two consents root the chain; the verdict that names the signer outright (no postage) is the one returned", recv([]cert.Cert{frontdoor, consentBob}, nil), inv, "#echo", k.bob, nil, nil)
	add("group-aud-rejects", "a last link addressed to group: verifies as a chain but rejects outside the membership profile", recv([]cert.Cert{consentBob}, nil), inv, "#echo", k.carol, []cert.Cert{bobToGroup}, nil)
	add("unrooted", "no consent of the receiver's roots the chain", recv(nil, nil), inv, "#echo", k.bob, []cert.Cert{consentBob}, nil)
	add("hot-key-links", "a link signed by a hot key resolves to the wallet that vouches for it", recv([]cert.Cert{consentWallet}, nil), inv, "#echo", k.carol, []cert.Cert{daveToCarol}, []cert.Cert{walletDave})
	add("hot-key-presents", "a hot key presents the wallet's consent alone: aud binds through a speak-as covering the verb", recv([]cert.Cert{consentWallet}, nil), inv, "#echo", k.dave, nil, []cert.Cert{walletDave})
	add("hot-key-verb-not-covered", "the speak-as must cover the chain's verb", recv([]cert.Cert{consentWallet}, nil), inv, "#echo", k.carol, []cert.Cert{daveToCarol}, []cert.Cert{walletDaveRelayOnly})
	add("hot-key-speak-as-expired", "a speak-as must be live at now", recv([]cert.Cert{consentWallet}, nil), inv, "#echo", k.carol, []cert.Cert{daveToCarol}, []cert.Cert{walletDaveExpired})
	add("answers-for-held", "the receiver answers for a principal whose speak-as to it the receiver HOLDS", recv([]cert.Cert{consentBobForWallet}, []cert.Cert{walletR}), inv, "#echo", k.bob, nil, nil)
	add("answers-for-presented-widens-nothing", "the same speak-as presented by the caller widens nothing", recv([]cert.Cert{consentBobForWallet}, nil), inv, "#echo", k.bob, nil, []cert.Cert{walletR})
	add("pin-trivial", "a pin at epoch 0 preserves every verdict", recv([]cert.Cert{consentWallet}, nil, trivialPin), inv, "#echo", k.carol, []cert.Cert{walletToCarol}, nil)
	add("pin-old-root-dies", "after a pinned rotation the old root key no longer resolves to the identity", recv([]cert.Cert{consentWallet}, nil, walletPin), inv, "#echo", k.carol, []cert.Cert{walletToCarol}, nil)
	add("pin-new-root-admitted", "the new root signs as the identity through the receiver's pin", recv([]cert.Cert{consentWallet}, nil, walletPin), inv, "#echo", k.carol, []cert.Cert{newRootToCarol}, nil)
	add("rotate-root-is-not-a-chain", "rotate-root never roots or links a chain", recv([]cert.Cert{consentBob}, nil), cert.VerbRotateRoot, "#echo", k.bob, nil, nil)
	return f
}

// buildReceiver decodes a case's receiver the way a second
// implementation would load its own state.
func buildReceiver(t *testing.T, rj receiverJSON) cert.Receiver {
	t.Helper()
	r := cert.Receiver{ID: cert.ActorID(rj.ID), Consents: decodeAll(t, rj.Consents), SpeakAs: decodeAll(t, rj.SpeakAs)}
	for _, pj := range rj.Pins {
		p := cert.NewPin(cert.ActorID(pj.Address), policyFromJSON(pj.Policy0))
		for _, rot := range pj.Rotations {
			certs := decodeAll(t, rot.Certs)
			if len(certs) == 0 || certs[0].Cav.Policy == nil {
				t.Fatalf("pin %s: rotation without certs", pj.Address)
			}
			if err := p.Hold(cert.Rotation{Address: p.Address, Epoch: rot.Epoch, Prev: policyFromJSON(rot.Prev), Next: *certs[0].Cav.Policy, Certs: certs}); err != nil {
				t.Fatalf("pin %s: hold: %v", pj.Address, err)
			}
		}
		r.Pins = append(r.Pins, p)
	}
	return r
}

func decodeAll(t *testing.T, raw []json.RawMessage) []cert.Cert {
	t.Helper()
	out := make([]cert.Cert, 0, len(raw))
	for i, w := range raw {
		c, err := cert.DecodeCert(w)
		if err != nil {
			t.Fatalf("cert %d: %v", i, err)
		}
		out = append(out, c)
	}
	return out
}

// runChainCase is the check a second implementation performs: build
// the receiver, verify, fold the rooted certs into a fresh mark.
func runChainCase(t *testing.T, c chainCase) chainExpect {
	t.Helper()
	r := buildReceiver(t, c.Receiver)
	eff, verified, err := cert.VerifyChain(r, cert.Verb(c.Verb), decodeAll(t, c.Chain), decodeAll(t, c.SpeakAs), cert.ActorID(c.Signer), c.Facet, c.Now)
	var out chainExpect
	for _, v := range verified {
		out.MarkBound = max(out.MarkBound, v.Iat)
	}
	if err != nil {
		out.Error = errorName(err)
		return out
	}
	out.OK = true
	tg := make([]string, len(eff.Cav.Target))
	for i, x := range eff.Cav.Target {
		tg[i] = string(x)
	}
	facet := eff.Cav.Facet
	if facet == nil {
		facet = []string{}
	}
	out.Eff = &effJSON{Aud: eff.Aud, Target: tg, Facet: facet, Postage: eff.Cav.Postage, Delegable: eff.Cav.Delegable, Exp: eff.Exp}
	return out
}

func TestChainVectors(t *testing.T) {
	path := filepath.Join(vectorDir, "chains.json")
	golden(t, path, genChains(t))

	var f chainFile
	readJSON(t, path, &f)
	if len(f.Cases) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range f.Cases {
		t.Run(c.Name, func(t *testing.T) {
			got := runChainCase(t, c)
			if got.OK != c.Expect.OK {
				t.Fatalf("ok = %v (%s), want %v", got.OK, got.Error, c.Expect.OK)
			}
			if got.Error != c.Expect.Error {
				t.Errorf("error = %q, want %q (informative)", got.Error, c.Expect.Error)
			}
			if got.MarkBound > c.Expect.MarkBound {
				t.Errorf("mark advanced to %d, beyond %d", got.MarkBound, c.Expect.MarkBound)
			}
			if c.Expect.OK {
				g, _ := json.Marshal(got.Eff)
				w, _ := json.Marshal(c.Expect.Eff)
				if string(g) != string(w) {
					t.Errorf("eff:\n got %s\nwant %s", g, w)
				}
			}
		})
	}
}
