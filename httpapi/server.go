package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/Bz-Lxt/eventmesh/engine"
)

type Server struct {
	mesh  *engine.Mesh
	addr  string
	http  *http.Server
}

func New(m *engine.Mesh, addr string) *Server {
	if addr == "" {
		addr = ":8080"
	}
	s := &Server{mesh: m, addr: addr}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/v1/events", s.handleEvents)
	mux.HandleFunc("/v1/events/", s.handleEventDetail)
	mux.HandleFunc("/v1/routes", s.handleRoutes)
	mux.HandleFunc("/v1/retry", s.handleRetry)
	mux.HandleFunc("/v1/ack", s.handleAck)
	mux.HandleFunc("/v1/dead", s.handleDead)
	mux.HandleFunc("/v1/deliveries", s.handleDeliveries)
	mux.HandleFunc("/v1/stats", s.handleStats)
	mux.HandleFunc("/", s.handleIndex)
	s.http = &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	return s
}

func (s *Server) ListenAndServe() error { return s.http.ListenAndServe() }

func (s *Server) Shutdown(ctx context.Context) error { return s.http.Shutdown(ctx) }

func (s *Server) Handler() http.Handler { return s.http.Handler }

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func readJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func trimSlash(p string) string {
	return strings.Trim(p, "/")
}
