package types

type Event struct {
	ID      string `json:"id"`
	Topic   string `json:"topic"`
	Body    string `json:"body"`
	Stamp   string `json:"stamp"`
	Created string `json:"created"`
}

func CloneEvent(e Event) Event { return e }

type EventSummary struct {
	Topic      string `json:"topic"`
	Count      int    `json:"count"`
	LastStamp  string `json:"last_stamp"`
	LastID     string `json:"last_id"`
}

func CollectEventIDs(items []Event) []string {
	out := make([]string, 0, len(items))
	for _, e := range items {
		out = append(out, e.ID)
	}
	return out
}

func UniqueTopics(items []Event) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(items))
	for _, e := range items {
		if !seen[e.Topic] {
			seen[e.Topic] = true
			out = append(out, e.Topic)
		}
	}
	return out
}
