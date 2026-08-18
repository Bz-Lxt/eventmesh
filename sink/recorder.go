package sink

import "context"

type Outcome struct {
	DeliveryID string
	Sink       string
	Ok         bool
	Status     int
	Error      string
}

type Recorder interface {
	Record(outcome Outcome)
}

type RecorderFunc func(Outcome)

func (f RecorderFunc) Record(o Outcome) { f(o) }

type MemoryRecorder struct {
	items []Outcome
}

func NewMemoryRecorder() *MemoryRecorder { return &MemoryRecorder{} }

func (m *MemoryRecorder) Record(o Outcome) {
	m.items = append(m.items, o)
}

func (m *MemoryRecorder) Items() []Outcome {
	out := make([]Outcome, len(m.items))
	copy(out, m.items)
	return out
}

func (m *MemoryRecorder) Count() int { return len(m.items) }

func (m *MemoryRecorder) ForSink(sink string) []Outcome {
	out := make([]Outcome, 0, len(m.items))
	for _, it := range m.items {
		if it.Sink == sink {
			out = append(out, it)
		}
	}
	return out
}

var _ Recorder = (*MemoryRecorder)(nil)

func DeliverWithRecorder(ctx context.Context, c *Client, sinkURL string, payload Payload, rec Recorder) Outcome {
	out := Outcome{DeliveryID: payload.ID, Sink: sinkURL}
	resp, err := c.Deliver(ctx, sinkURL, payload)
	if err != nil {
		out.Error = err.Error()
		out.Ok = false
	} else {
		out.Status = resp.StatusCode
		out.Ok = resp.StatusCode >= 200 && resp.StatusCode < 300
	}
	if rec != nil {
		rec.Record(out)
	}
	return out
}
