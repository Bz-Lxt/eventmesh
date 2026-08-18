package config

import "strings"

func ValidDir(dir string) bool {
	dir = strings.TrimSpace(dir)
	if dir == "" || dir == "/" {
		return false
	}
	return !strings.Contains(dir, "\x00")
}

func ValidAddr(addr string) bool {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return false
	}
	if !strings.Contains(addr, ":") {
		return false
	}
	return !strings.ContainsAny(addr, " \t")
}

func ValidSink(sink string) bool {
	sink = strings.TrimSpace(sink)
	if sink == "" {
		return false
	}
	return strings.HasPrefix(sink, "http://") || strings.HasPrefix(sink, "https://")
}

func ValidTopic(topic string) bool {
	topic = strings.TrimSpace(topic)
	if topic == "" {
		return false
	}
	for _, r := range topic {
		if r == ' ' || r == '\n' || r == '\r' || r == '\t' {
			return false
		}
	}
	return true
}
