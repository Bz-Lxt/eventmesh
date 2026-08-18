package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/Bz-Lxt/eventmesh/types"
	"github.com/Bz-Lxt/eventmesh/web"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(200)
	_, _ = w.Write(web.Index())
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		n := parseIntDefault(r.URL.Query().Get("n"), 100)
		topic := r.URL.Query().Get("topic")
		if topic != "" {
			l, err := s.mesh.ListEventsByTopic(r.Context(), topic, n)
			respond(w, l, err)
			return
		}
		l, err := s.mesh.ListEvents(r.Context(), n)
		respond(w, l, err)
	case http.MethodPost:
		var req struct {
			Topic string `json:"topic"`
			Body  string `json:"body"`
		}
		if err := readJSON(r, &req); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		ev, err := s.mesh.Publish(r.Context(), req.Topic, req.Body)
		respond(w, ev, err)
	default:
		writeJSON(w, 405, map[string]string{"error": "method"})
	}
}

func (s *Server) handleEventDetail(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/v1/events/")
	if id == "" {
		writeJSON(w, 400, map[string]string{"error": "missing id"})
		return
	}
	d, err := s.mesh.EventDetail(r.Context(), id)
	respond(w, d, err)
}

func (s *Server) handleRoutes(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		l, err := s.mesh.ListRoutes(r.Context())
		respond(w, l, err)
	case http.MethodPost:
		var req struct {
			Topic string `json:"topic"`
			Sink  string `json:"sink"`
		}
		if err := readJSON(r, &req); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		rt, err := s.mesh.Bind(r.Context(), req.Topic, req.Sink)
		respond(w, rt, err)
	default:
		writeJSON(w, 405, map[string]string{"error": "method"})
	}
}

func (s *Server) handleRetry(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	l, err := s.mesh.Retry(r.Context())
	respond(w, l, err)
}

func (s *Server) handleAck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	d, err := s.mesh.Ack(r.Context(), req.ID)
	respond(w, d, err)
}

func (s *Server) handleDead(w http.ResponseWriter, r *http.Request) {
	l, err := s.mesh.Dead(r.Context())
	respond(w, l, err)
}

func (s *Server) handleDeliveries(w http.ResponseWriter, r *http.Request) {
	n := parseIntDefault(r.URL.Query().Get("n"), 30)
	l, _ := s.mesh.RecentDeliveries(r.Context(), n)
	writeJSON(w, 200, l)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	st, err := s.mesh.Stats(r.Context())
	respond(w, st, err)
}

func respond(w http.ResponseWriter, v any, err error) {
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	if v == nil {
		v = struct{}{}
	}
	writeJSON(w, 200, v)
}

func statusOf(err error) int {
	switch err {
	case types.ErrInvalid:
		return 400
	case types.ErrNotFound:
		return 404
	case types.ErrQuota, types.ErrConflict:
		return 409
	case types.ErrCanceled:
		return 499
	default:
		return 500
	}
}

func parseIntDefault(s string, def int) int {
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return def
	}
	return n
}
