package parent_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/marnyg/sap/actors/parent"
	"github.com/marnyg/sap/protocol/cert"
	"github.com/marnyg/sap/protocol/facethttp"
)

// TestRejectOpenEventsStream: a POST /events whose body never ends — a
// child's live stream — that the parent refuses gets its 403 at once,
// not after net/http has tried to drain the body (the stall seen
// 2026-11-29): from a peer that is not the session's child, and for an
// invalid id.
func TestRejectOpenEventsStream(t *testing.T) {
	r := setup(t, false)
	child, stranger := r.actor("child").ID(), r.actor("stranger").ID()
	if err := r.store.Create(parent.Session{ID: "s1", Owner: owner, Prompt: "p"}); err != nil {
		t.Fatal(err)
	}
	if err := r.store.Started("s1", child, "lease1"); err != nil {
		t.Fatal(err)
	}
	if err := r.store.SetRun("s1", "run1"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, path string }{
		{"not the session's child", "/events/run1?from=0"},
		{"unknown run", "/events/nosuchrun?from=0"},
		{"invalid id", "/events/bad.id?from=0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if code := r.postOpen(t, stranger, tc.path, 5*time.Second); code != http.StatusForbidden {
				t.Fatalf("status %d, want 403", code)
			}
		})
	}
}

// postOpen POSTs to the agent-events server as peer with a body that
// never ends (an io.Pipe that is sent one line and then held open) and
// returns the response status, failing if none arrives within limit.
// The round trip runs aside: a cancelled request whose body is still
// being written waits for that write, so only closing the pipe — what
// the child does on giving up — ends it.
func (r *rig) postOpen(t *testing.T, peer cert.ActorID, path string, limit time.Duration) int {
	t.Helper()
	tr := &http.Transport{
		DialContext: func(context.Context, string, string) (net.Conn, error) {
			c1, c2 := net.Pipe()
			go r.ln.Push(context.Background(), c2, cert.Identity{Key: peer}, peer)
			return facethttp.Dialed(c1, string(peer), r.pa.ID()), nil
		},
	}
	t.Cleanup(tr.CloseIdleConnections)
	pr, pw := io.Pipe()
	defer pw.Close()
	go pw.Write([]byte("{\"type\":\"agent_start\"}\n"))
	req, err := http.NewRequestWithContext(r.ctx, http.MethodPost, "http://parent"+path, pr)
	if err != nil {
		t.Fatal(err)
	}
	type result struct {
		resp *http.Response
		err  error
	}
	done := make(chan result, 1)
	go func() {
		resp, err := tr.RoundTrip(req)
		done <- result{resp, err}
	}()
	select {
	case res := <-done:
		if res.err != nil {
			t.Fatal(res.err)
		}
		defer res.resp.Body.Close()
		_, _ = io.Copy(io.Discard, res.resp.Body)
		return res.resp.StatusCode
	case <-time.After(limit):
		pw.CloseWithError(errors.New("test gave up"))
		<-done
		t.Fatalf("no reply within %v", limit)
		return 0
	}
}
