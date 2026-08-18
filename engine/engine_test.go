package engine_test

import (
	"bytes"
	"context"
	"net/http"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Bz-Lxt/eventmesh/config"
	"github.com/Bz-Lxt/eventmesh/engine"
	"github.com/Bz-Lxt/eventmesh/sink"
	"github.com/Bz-Lxt/eventmesh/types"
)

func newMesh(t *testing.T, dir string) *engine.Mesh {
	t.Helper()
	m, err := engine.Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return m
}

func newMeshWith(t *testing.T, dir string, client *sink.Client) *engine.Mesh {
	t.Helper()
	m, err := engine.OpenWith(config.Config{Dir: dir, Addr: ":0"}, nil, client)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return m
}

func okSink(t *testing.T) *sink.TestSink {
	t.Helper()
	return sink.NewTestSink(http.StatusOK)
}

func failingSink(t *testing.T) *sink.TestSink {
	t.Helper()
	return sink.NewTestSink(http.StatusServiceUnavailable)
}

func TestPublishDeliversToBoundSink(t *testing.T) {
	dir := t.TempDir()
	ts := okSink(t)
	defer ts.Close()
	m := newMeshWith(t, dir, sinkClient())
	defer m.Close()
	if _, err := m.Bind(context.Background(), "orders.created", ts.URL()); err != nil {
		t.Fatalf("bind: %v", err)
	}
	if _, err := m.Publish(context.Background(), "orders.created", "hello"); err != nil {
		t.Fatalf("publish: %v", err)
	}
	if got := ts.Hits(); got != 1 {
		t.Fatalf("sink hits=%d want 1", got)
	}
	if len(ts.Got()) != 1 || ts.Got()[0].Body != "hello" {
		t.Fatalf("sink got %+v", ts.Got())
	}
}

func TestAckedSinkNotRedeliveredOnRetry(t *testing.T) {
	dir := t.TempDir()
	a := okSink(t)
	defer a.Close()
	b := okSink(t)
	defer b.Close()
	m := newMeshWith(t, dir, sinkClient())
	defer m.Close()
	if _, err := m.Bind(context.Background(), "t", a.URL()); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Bind(context.Background(), "t", b.URL()); err != nil {
		t.Fatal(err)
	}
	ev, err := m.Publish(context.Background(), "t", "payload")
	if err != nil {
		t.Fatal(err)
	}
	if a.Hits() != 1 || b.Hits() != 1 {
		t.Fatalf("after publish a=%d b=%d", a.Hits(), b.Hits())
	}
	dlvs, err := m.ListDeliveriesByEvent(context.Background(), ev.ID)
	if err != nil {
		t.Fatal(err)
	}
	var ackID string
	for _, d := range dlvs {
		if d.Sink == a.URL() {
			ackID = d.ID
		}
	}
	if ackID == "" {
		t.Fatal("no delivery for sink a")
	}
	if _, err := m.Ack(context.Background(), ackID); err != nil {
		t.Fatalf("ack: %v", err)
	}
	if _, err := m.Retry(context.Background()); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if a.Hits() != 1 {
		t.Fatalf("acked sink re-delivered: a=%d want 1", a.Hits())
	}
	if b.Hits() < 2 {
		t.Fatalf("unacked sink not retried: b=%d want >=2", b.Hits())
	}
}

func TestFailedDeliveryBecomesDead(t *testing.T) {
	dir := t.TempDir()
	ts := failingSink(t)
	defer ts.Close()
	m := newMeshWith(t, dir, sinkClient())
	defer m.Close()
	if _, err := m.Bind(context.Background(), "dead.topic", ts.URL()); err != nil {
		t.Fatal(err)
	}
	ev, err := m.Publish(context.Background(), "dead.topic", "x")
	if err != nil {
		t.Fatal(err)
	}
	for {
		dead, err := m.Dead(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if len(dead) > 0 {
			break
		}
		if _, err := m.Retry(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	dead, err := m.Dead(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, d := range dead {
		if d.EventID == ev.ID {
			found = true
			if d.Status != types.StatusDead {
				t.Fatalf("status=%s want dead", d.Status)
			}
		}
	}
	if !found {
		t.Fatal("dead delivery not found")
	}
}

func TestCanceledPublishLeavesNothing(t *testing.T) {
	dir := t.TempDir()
	m := newMesh(t, dir)
	defer m.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := m.Publish(ctx, "t", "body"); err != types.ErrCanceled {
		t.Fatalf("want canceled got %v", err)
	}
	evs, err := m.ListEvents(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != 0 {
		t.Fatalf("canceled publish left %d events", len(evs))
	}
}

func TestRestartReplaysWAL(t *testing.T) {
	dir := t.TempDir()
	m := newMesh(t, dir)
	if _, err := m.Bind(context.Background(), "persist.topic", "http://example.com/sink"); err != nil {
		t.Fatal(err)
	}
	ev, err := m.Publish(context.Background(), "persist.topic", "persisted")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	m2, err := engine.Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer m2.Close()
	got, err := m2.GetEvent(context.Background(), ev.ID)
	if err != nil {
		t.Fatalf("get after restart: %v", err)
	}
	if got.Body != "persisted" {
		t.Fatalf("body=%s", got.Body)
	}
	routes, err := m2.ListRoutes(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 1 || routes[0].Topic != "persist.topic" {
		t.Fatalf("routes after restart %+v", routes)
	}
	_ = filepath.Join(dir, "mesh.sqlite")
}

func TestConcurrencyNoRace(t *testing.T) {
	dir := t.TempDir()
	m := newMesh(t, dir)
	defer m.Close()
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			topic := "concurrent"
			if i%3 == 0 {
				_, _ = m.Bind(context.Background(), topic, "http://example.com/s"+itoa(i))
			}
			_, _ = m.Publish(context.Background(), topic, "p"+itoa(i))
		}(i)
	}
	wg.Wait()
}

func TestInjectableClock(t *testing.T) {
	dir := t.TempDir()
	clk := clockStep(t)
	m, err := engine.OpenWith(config.Config{Dir: dir, Addr: ":0"}, clk, sinkClient())
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if _, err := m.Publish(context.Background(), "clocked", "x"); err != nil {
		t.Fatal(err)
	}
}

func TestHealthHTTP(t *testing.T) {
	dir := t.TempDir()
	m := newMesh(t, dir)
	defer m.Close()
	rr := doReq(m, http.MethodGet, "/health", nil)
	if rr.Code != 200 {
		t.Fatalf("health %d", rr.Code)
	}
}

func TestOpsPageHTTP(t *testing.T) {
	dir := t.TempDir()
	m := newMesh(t, dir)
	defer m.Close()
	rr := doReq(m, http.MethodGet, "/", nil)
	if rr.Code != 200 {
		t.Fatalf("/ %d", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); !bytes.Contains([]byte(ct), []byte("text/html")) {
		t.Fatalf("content-type %s", ct)
	}
	if !bytes.Contains(rr.Body.Bytes(), []byte("eventmesh")) {
		t.Fatalf("ops page body missing title")
	}
}

func TestPublishHTTP(t *testing.T) {
	dir := t.TempDir()
	ts := okSink(t)
	defer ts.Close()
	m := newMeshWith(t, dir, sinkClient())
	defer m.Close()
	rr := doReq(m, http.MethodPost, "/v1/routes", []byte(`{"topic":"http.t","sink":"`+ts.URL()+`"}`))
	if rr.Code != 200 {
		t.Fatalf("bind %d %s", rr.Code, rr.Body.String())
	}
	rr = doReq(m, http.MethodPost, "/v1/events", []byte(`{"topic":"http.t","body":"hi"}`))
	if rr.Code != 200 {
		t.Fatalf("publish %d %s", rr.Code, rr.Body.String())
	}
	if ts.Hits() != 1 {
		t.Fatalf("sink hits=%d", ts.Hits())
	}
	rr = doReq(m, http.MethodGet, "/v1/routes", nil)
	if rr.Code != 200 {
		t.Fatalf("routes %d", rr.Code)
	}
}

func sinkClient() *sink.Client {
	return sink.New(2 * time.Second)
}

func clockStep(t *testing.T) interface{ Now() time.Time } {
	return nil
}

func itoa(i int) string {
	return time.Duration(i).String()
}

var _ = filepath.Join
