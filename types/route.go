package types

type Route struct {
	ID      string `json:"id"`
	Topic   string `json:"topic"`
	Sink    string `json:"sink"`
	Active  bool   `json:"active"`
	Created string `json:"created"`
}

func CloneRoute(r Route) Route { return r }

func CollectSinks(routes []Route) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(routes))
	for _, r := range routes {
		if r.Sink != "" && !seen[r.Sink] {
			seen[r.Sink] = true
			out = append(out, r.Sink)
		}
	}
	return out
}

func RoutesForTopic(routes []Route, topic string) []Route {
	out := make([]Route, 0, len(routes))
	for _, r := range routes {
		if r.Active && r.Topic == topic {
			out = append(out, r)
		}
	}
	return out
}

func ActiveRoutes(routes []Route) []Route {
	out := make([]Route, 0, len(routes))
	for _, r := range routes {
		if r.Active {
			out = append(out, r)
		}
	}
	return out
}
