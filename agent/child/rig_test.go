package child_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"sync/atomic"
	"testing"
	"time"

	sapchild "github.com/marnyg/sap/actors/child"
	"github.com/marnyg/sap/agent/child"
	"github.com/marnyg/sap/protocol/actor"
	"github.com/marnyg/sap/protocol/cert"
	"github.com/marnyg/sap/protocol/postage"
	"github.com/marnyg/sap/protocol/provisioner"
	"github.com/marnyg/sap/protocol/spawn"
)

const (
	t0    int64 = 1_800_000_000
	image       = "ghcr.io/x/child@sha256:0000000000000000000000000000000000000000000000000000000000000000"
)

// rig: a parent with a spawner, a provisioner whose driver "starts the
// container" by running sap's child.Run in-process with an agent wired
// in (runChild), all on one memory network under one settable clock.
// The beat runs on wall time (short); the certs' clock is the fake one,
// advanced by the test. The lifecycle half of this rig (bornOnly,
// extends) stays with sap's child tests (actors/child/child_test.go).
type rig struct {
	t      *testing.T
	ctx    context.Context
	cancel context.CancelFunc
	net    *actor.MemoryNetwork
	clock  atomic.Int64
	parent *actor.Actor
	sp     *spawn.Spawner
	prov   *actor.Actor
	drv    *driver
}

type driver struct {
	r     *rig
	opts  sapchild.Options
	ended chan error // runChild's return
	// runCtx, when set, is the child's context instead of the rig's: a
	// test that ends the child alone (deadline) cancels it.
	runCtx context.Context
	// task, when set, wires an agent into the child (runChild).
	task *child.TaskOptions
}

func (d *driver) Start(_ context.Context, spec provisioner.StartSpec) (provisioner.Handle, error) {
	in, err := spawn.DecodeIntro(spec.Params)
	if err != nil {
		return "", err
	}
	a := d.r.actor("child")
	go func() { _ = a.Listen(d.r.ctx) }()
	rctx := d.r.ctx
	if d.runCtx != nil {
		rctx = d.runCtx
	}
	opts, task := d.opts, d.task
	go func() { d.ended <- runChild(rctx, a, in, opts, task) }()
	return provisioner.Handle("ctr-" + spec.Lease), nil
}

// runChild is what agent/cmd/child does: sap's child.Run, with an
// agent wired in through Options.OnGrants when task is set, shut down
// once Run has returned.
func runChild(ctx context.Context, a *actor.Actor, in spawn.Intro, opts sapchild.Options, task *child.TaskOptions) error {
	if task == nil {
		return sapchild.Run(ctx, a, in, opts)
	}
	ag, err := child.NewAgent(ctx, a, in.Parent, *task, nil)
	if err != nil {
		return err
	}
	ag.Install()
	opts.Serves = append([]string{sapchild.FacetPing}, ag.Facets()...)
	opts.OnGrants = ag.OnGrants
	err = sapchild.Run(ctx, a, in, opts)
	ag.Shutdown()
	return err
}

func (d *driver) Extend(context.Context, provisioner.Handle, int64) error { return nil }
func (d *driver) Kill(context.Context, provisioner.Handle) error          { return nil }
func (d *driver) List(context.Context) ([]provisioner.Running, error)     { return nil, nil }

func setup(t *testing.T, opts sapchild.Options) *rig {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	r := &rig{t: t, ctx: ctx, cancel: cancel, net: actor.NewMemoryNetwork()}
	t.Cleanup(cancel)
	r.clock.Store(t0)

	r.parent = r.actor("parent")
	r.sp = spawn.New(r.parent)
	r.sp.Postage = postage.Require(8)
	r.sp.Window = 10 * 60
	// Longer than the window: the lease's first deadline is the window's
	// end, and #extend only fires when a re-issued exp goes past it.
	r.sp.KitTTL = 20 * 60

	r.prov = r.actor("prov")
	r.drv = &driver{r: r, opts: opts, ended: make(chan error, 1)}
	c, err := cert.Sign(cert.Cert{
		Aud: string(r.parent.ID()),
		Can: cert.VerbInvoke,
		Cav: cert.Caveats{Target: []cert.ActorID{r.prov.ID()}, Facet: []string{spawn.FacetSpawn, spawn.FacetExtend, spawn.FacetKill}},
		Iat: t0,
		Exp: t0 + 24*3600,
	}, r.prov.Signer)
	if err != nil {
		t.Fatal(err)
	}
	r.prov.Consents = []cert.Cert{c}
	provisioner.New(r.prov, r.drv)
	r.sp.Provisioner = r.prov.ID()

	r.start(r.prov)
	r.start(r.parent)
	if err := r.parent.UpdateLocation(r.prov.ID(), r.prov.CurrentLocation()); err != nil {
		t.Fatal(err)
	}
	return r
}

func (r *rig) actor(name string) *actor.Actor {
	r.t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		r.t.Fatal(err)
	}
	s := cert.NewEdSigner(priv)
	ep, err := r.net.Bind(s.ActorID(), name)
	if err != nil {
		r.t.Fatal(err)
	}
	a := actor.New(s, ep)
	a.Clock = r.clock.Load
	return a
}

func (r *rig) start(a *actor.Actor) {
	r.t.Helper()
	go func() { _ = a.Listen(r.ctx) }()
	if _, err := a.PublishLocation(3600); err != nil {
		r.t.Fatal(err)
	}
}

func (r *rig) spawn(t *testing.T, spec spawn.Spec) spawn.Birth {
	t.Helper()
	ctx, cancel := context.WithTimeout(r.ctx, 5*time.Second)
	defer cancel()
	pr, err := r.sp.Spawn(ctx, spec)
	if err != nil {
		t.Fatalf("spawn: %v", err)
	}
	b, err := pr.Wait(ctx)
	if err != nil {
		t.Fatalf("promise: %v", err)
	}
	return b
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %s", what)
}

// TestNewAgentNeedsPiAndDial: an agent without a pi binary or a dialer
// is a construction error, not a child that refuses every #task.
func TestNewAgentNeedsPiAndDial(t *testing.T) {
	r := setup(t, sapchild.Options{})
	if _, err := child.NewAgent(r.ctx, r.parent, r.parent.ID(), child.TaskOptions{}, nil); err == nil {
		t.Fatal("NewAgent without PiBin and Dial succeeded")
	}
}
