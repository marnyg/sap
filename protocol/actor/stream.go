package actor

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/marnyg/sap/protocol/cert"
)

// Chain-on-connect (domain-model "Chain-on-connect"; ADR-0013 step 1,
// sap-5m0): a stream facet between two actors is admitted by the same
// rule an inbound envelope gets. The caller's first bytes are a
// Preamble; the receiver runs AdmitStream on it with the transport's
// authenticated peer key as the signer. This is an ADR-0005-style
// addition to the runtime — the verifier (cert.VerifyChain) is
// untouched; what moved here is the one place a stream receiver
// assembles its Receiver, so no caller can drop a field of it again
// (pins were dropped twice before this lived in the protocol).

// ErrPreamble marks a preamble that does not decode: malformed JSON, an
// unknown field, or a cert that fails cert.DecodeCert. A caller maps it
// to "malformed preamble", distinct from ErrNotAuthorized.
var ErrPreamble = errors.New("actor: malformed preamble")

// ErrNotAuthorized marks a preamble that decodes but whose chain does
// not admit (peer, facet) at this actor; the wrapped error is
// cert.VerifyChain's.
var ErrNotAuthorized = errors.New("actor: stream not authorized")

// Preamble is the chain-on-connect bundle a caller sends first on a
// stream facet: the chain to (receiver, facet) and the caller's held
// speak-as certs (sent even when empty, so the receiver's VerifyChain
// call is the general one). Each cert is in wire form.
type Preamble struct {
	Chain   []json.RawMessage `json:"chain"`
	SpeakAs []json.RawMessage `json:"speak_as"`
}

// EncodePreamble builds the wire bundle from decoded certs.
func EncodePreamble(chain, speakAs []cert.Cert) ([]byte, error) {
	enc := func(cs []cert.Cert) ([]json.RawMessage, error) {
		out := make([]json.RawMessage, 0, len(cs))
		for _, c := range cs {
			raw, err := cert.Encode(c)
			if err != nil {
				return nil, err
			}
			out = append(out, raw)
		}
		return out, nil
	}
	c, err := enc(chain)
	if err != nil {
		return nil, err
	}
	s, err := enc(speakAs)
	if err != nil {
		return nil, err
	}
	return json.Marshal(Preamble{Chain: c, SpeakAs: s})
}

// DecodePreamble parses the wire bundle strictly (unknown fields
// rejected, each cert through cert.DecodeCert). Every error wraps
// ErrPreamble.
func DecodePreamble(raw []byte) (chain, speakAs []cert.Cert, err error) {
	var p Preamble
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return nil, nil, fmt.Errorf("%w: %w", ErrPreamble, err)
	}
	dec1 := func(rs []json.RawMessage) ([]cert.Cert, error) {
		out := make([]cert.Cert, 0, len(rs))
		for _, r := range rs {
			c, err := cert.DecodeCert(r)
			if err != nil {
				return nil, fmt.Errorf("%w: %w", ErrPreamble, err)
			}
			out = append(out, c)
		}
		return out, nil
	}
	if chain, err = dec1(p.Chain); err != nil {
		return nil, nil, err
	}
	if speakAs, err = dec1(p.SpeakAs); err != nil {
		return nil, nil, err
	}
	return chain, speakAs, nil
}

// AdmitStream is chain-on-connect's receiver side: it decodes preamble
// and runs cert.VerifyChain exactly as the mailbox loop does for an
// inbound envelope — this actor's held consents, held speak-as AND
// held pins (ADR-0011: a pinned, rotated identity resolves through its
// pin here as it does on the envelope path), the verb Verbs binds for
// facet (invoke by default), signer = peer (the transport-authenticated
// key), at the effective clock Now(). The verified set is fed to the
// low-water mark on BOTH outcomes (invariant 9, clock contract
// ADR-0019), as process() does.
//
// nil admits. A decode failure wraps ErrPreamble (nothing was verified,
// the mark is untouched); a refusal wraps ErrNotAuthorized and
// VerifyChain's error. Safe on any goroutine: it reads only snapshots
// and the self-guarding mark.
func (a *Actor) AdmitStream(peer cert.ActorID, facet string, preamble []byte) error {
	chain, speakAs, err := DecodePreamble(preamble)
	if err != nil {
		return err
	}
	consents, held := a.authority()
	rcv := cert.Receiver{ID: a.ID(), Consents: consents, SpeakAs: held, Pins: a.Pins()}
	_, verified, err := cert.VerifyChain(rcv, a.verbFor(facet), chain, speakAs, peer, facet, a.Now())
	a.Observe(verified)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNotAuthorized, err)
	}
	return nil
}
