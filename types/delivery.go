package types

type Delivery struct {
	ID        string `json:"id"`
	EventID   string `json:"event_id"`
	Topic     string `json:"topic"`
	Sink      string `json:"sink"`
	Status    string `json:"status"`
	Tries     int    `json:"tries"`
	LastError string `json:"last_error,omitempty"`
	Created   string `json:"created"`
	Updated   string `json:"updated"`
}

func CloneDelivery(d Delivery) Delivery { return d }

type DeliveryKey struct {
	EventID string
	Sink    string
}

func KeyOf(d Delivery) DeliveryKey { return DeliveryKey{EventID: d.EventID, Sink: d.Sink} }

func CollectDeliveryIDs(items []Delivery) []string {
	out := make([]string, 0, len(items))
	for _, d := range items {
		out = append(out, d.ID)
	}
	return out
}

func DeliveriesForEvent(items []Delivery, eventID string) []Delivery {
	out := make([]Delivery, 0, len(items))
	for _, d := range items {
		if d.EventID == eventID {
			out = append(out, d)
		}
	}
	return out
}

func DeliveriesByStatus(items []Delivery, status string) []Delivery {
	out := make([]Delivery, 0, len(items))
	for _, d := range items {
		if d.Status == status {
			out = append(out, d)
		}
	}
	return out
}

func AckedSinks(items []Delivery) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(items))
	for _, d := range items {
		if d.Status == StatusAcked && !seen[d.Sink] {
			seen[d.Sink] = true
			out = append(out, d.Sink)
		}
	}
	return out
}
