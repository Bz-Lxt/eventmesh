package route

import "strings"

type Rule struct {
	Topic string
	Sink  string
}

type Table struct{ rules []Rule }

func New() *Table { return &Table{} }

func (t *Table) Add(topic, sink string) {
	topic = strings.ToLower(strings.TrimSpace(topic))
	sink = strings.TrimSpace(sink)
	t.rules = append(t.rules, Rule{Topic: topic, Sink: sink})
}

func (t *Table) Lookup(topic string) []string {
	topic = strings.ToLower(strings.TrimSpace(topic))
	out := make([]string, 0, len(t.rules))
	for _, r := range t.rules {
		if r.Topic == topic {
			out = append(out, r.Sink)
		}
	}
	return out
}

func (t *Table) Remove(topic, sink string) {
	topic = strings.ToLower(strings.TrimSpace(topic))
	sink = strings.TrimSpace(sink)
	out := t.rules[:0]
	for _, r := range t.rules {
		if r.Topic == topic && r.Sink == sink {
			continue
		}
		out = append(out, r)
	}
	t.rules = out
}

func (t *Table) Dump() []Rule {
	out := make([]Rule, len(t.rules))
	copy(out, t.rules)
	return out
}

func (t *Table) Size() int { return len(t.rules) }

func MatchTopic(pattern, topic string) bool {
	pattern = strings.ToLower(strings.TrimSpace(pattern))
	topic = strings.ToLower(strings.TrimSpace(topic))
	if pattern == "" || pattern == "*" {
		return true
	}
	if strings.HasSuffix(pattern, ".*") {
		base := pattern[:len(pattern)-2]
		return strings.HasPrefix(topic, base+".") || topic == base
	}
	return pattern == topic
}

func NormalizeTopic(topic string) string {
	return strings.ToLower(strings.TrimSpace(topic))
}
