package httpapi_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Bz-Lxt/eventmesh/config"
	"github.com/Bz-Lxt/eventmesh/engine"
	"github.com/Bz-Lxt/eventmesh/httpapi"
	"github.com/Bz-Lxt/eventmesh/sink"
)

func newServer(t *testing.T) (*httptest.Server, *engine.Mesh, *sink.TestSink) {
	t.Helper()
	dir := t.TempDir()
	ts := sink.NewTestSink(http.StatusOK)
	client := sink.New(0)
	m, err := engine.OpenWith(config.Config{Dir: dir, Addr: ":0"}, nil, client)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	srv := httpapi.New(m, ":0")
	hs := httptest.NewServer(srv.Handler())
	return hs, m, ts
}

func TestHealthOK(t *testing.T) {
	hs, m, _ := newServer(t)
	defer hs.Close()
	defer m.Close()
	resp, err := http.Get(hs.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestOpsPageServed(t *testing.T) {
	hs, m, _ := newServer(t)
	defer hs.Close()
	defer m.Close()
	resp, err := http.Get(hs.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if !bytes.Contains(body, []byte("eventmesh")) {
		t.Fatalf("ops page missing title")
	}
}

func TestRouteAndEventFlow(t *testing.T) {
	hs, m, ts := newServer(t)
	defer hs.Close()
	defer m.Close()
	defer ts.Close()

	routeBody := bytes.NewBufferString(`{"topic":"flow.t","sink":"` + ts.URL() + `"}`)
	resp, err := http.Post(hs.URL+"/v1/routes", "application/json", routeBody)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		t.Fatalf("bind %d %s", resp.StatusCode, b)
	}
	resp.Body.Close()

	evBody := bytes.NewBufferString(`{"topic":"flow.t","body":"hi"}`)
	resp, err = http.Post(hs.URL+"/v1/events", "application/json", evBody)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("publish %d %s", resp.StatusCode, b)
	}
	if ts.Hits() != 1 {
		t.Fatalf("sink hits=%d", ts.Hits())
	}
}

func TestStatsEndpoint(t *testing.T) {
	hs, m, _ := newServer(t)
	defer hs.Close()
	defer m.Close()
	resp, err := http.Get(hs.URL + "/v1/stats")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestDeadAndRetryEndpoints(t *testing.T) {
	dir := t.TempDir()
	ts := sink.NewTestSink(http.StatusServiceUnavailable)
	defer ts.Close()
	client := sink.New(0)
	m, err := engine.OpenWith(config.Config{Dir: dir, Addr: ":0"}, nil, client)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	srv := httpapi.New(m, ":0")
	hs := httptest.NewServer(srv.Handler())
	defer hs.Close()

	_, err = m.Bind(context.Background(), "dead.t", ts.URL())
	if err != nil {
		t.Fatal(err)
	}
	_, err = m.Publish(context.Background(), "dead.t", "x")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		if _, err := m.Retry(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	resp, err := http.Get(hs.URL + "/v1/dead")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("dead %d", resp.StatusCode)
	}
}
