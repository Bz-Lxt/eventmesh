package sink

import (
	"net/http"
	"net/http/httptest"
	"sync"
)

type TestSink struct {
	server *httptest.Server
	mu     sync.Mutex
	got    []Payload
	hits   int
	status int
}

func NewTestSink(status int) *TestSink {
	ts := &TestSink{status: status}
	if ts.status == 0 {
		ts.status = http.StatusOK
	}
	ts.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p Payload
		_ = decode(r, &p)
		ts.mu.Lock()
		ts.got = append(ts.got, p)
		ts.hits++
		s := ts.status
		ts.mu.Unlock()
		w.WriteHeader(s)
	}))
	return ts
}

func (ts *TestSink) URL() string { return ts.server.URL }

func (ts *TestSink) Hits() int {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	return ts.hits
}

func (ts *TestSink) Got() []Payload {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	out := make([]Payload, len(ts.got))
	copy(out, ts.got)
	return out
}

func (ts *TestSink) Reset() {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	ts.got = ts.got[:0]
	ts.hits = 0
}

func (ts *TestSink) SetStatus(status int) {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	ts.status = status
}

func (ts *TestSink) Close() {
	ts.server.Close()
}

func decode(r *http.Request, p *Payload) error {
	return jsonDecoder(r).Decode(p)
}
