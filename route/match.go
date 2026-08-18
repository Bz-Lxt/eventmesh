package route

import "strings"

func MatchSink(sink string) bool {
	sink = strings.TrimSpace(sink)
	if sink == "" {
		return false
	}
	return strings.HasPrefix(sink, "http://") || strings.HasPrefix(sink, "https://")
}

func HostOf(sink string) string {
	s := strings.TrimSpace(sink)
	s = strings.TrimPrefix(strings.TrimPrefix(s, "https://"), "http://")
	if i := strings.IndexAny(s, "/?"); i >= 0 {
		s = s[:i]
	}
	return s
}

func PathOf(sink string) string {
	s := strings.TrimSpace(sink)
	rest := s
	if i := strings.Index(rest, "://"); i >= 0 {
		rest = rest[i+3:]
	}
	if i := strings.IndexByte(rest, '/'); i >= 0 {
		return rest[i:]
	}
	return "/"
}

func EqualSink(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}
