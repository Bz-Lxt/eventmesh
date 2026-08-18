package sink

import (
	"net/url"
	"strings"
)

type Registry struct {
	sinks map[string]string
}

func NewRegistry() *Registry {
	return &Registry{sinks: map[string]string{}}
}

func (r *Registry) Register(name, endpoint string) {
	r.sinks[strings.TrimSpace(name)] = strings.TrimSpace(endpoint)
}

func (r *Registry) Resolve(name string) string {
	return r.sinks[strings.TrimSpace(name)]
}

func (r *Registry) All() map[string]string {
	out := make(map[string]string, len(r.sinks))
	for k, v := range r.sinks {
		out[k] = v
	}
	return out
}

func (r *Registry) Size() int { return len(r.sinks) }

func ResolveEndpoint(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return raw
	}
	if u, err := url.Parse(raw); err == nil && u.Host != "" {
		return raw
	}
	return ""
}
