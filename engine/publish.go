package engine

import (
	"context"
	"strings"

	"github.com/Bz-Lxt/eventmesh/config"
	"github.com/Bz-Lxt/eventmesh/policy"
	"github.com/Bz-Lxt/eventmesh/sink"
	"github.com/Bz-Lxt/eventmesh/store"
	"github.com/Bz-Lxt/eventmesh/textutil"
	"github.com/Bz-Lxt/eventmesh/types"
	"github.com/Bz-Lxt/eventmesh/wal"
)

func (m *Mesh) Publish(ctx context.Context, topic, body string) (types.Event, error) {
	if err := ctx.Err(); err != nil {
		return types.Event{}, types.ErrCanceled
	}
	topic = textutil.Lower(topic)
	body = strings.TrimSpace(body)
	if !config.ValidTopic(topic) {
		return types.Event{}, types.ErrInvalid
	}
	if !textutil.NonEmpty(body) {
		return types.Event{}, types.ErrInvalid
	}
	if !m.quota.Acquire() {
		return types.Event{}, types.ErrQuota
	}
	defer m.quota.Release()

	now := m.now()
	ev := types.Event{
		ID:      m.newID("event"),
		Topic:   topic,
		Body:    textutil.Clip(body, 64*1024),
		Stamp:   now,
		Created: now,
	}
	routes, err := m.db.RoutesForTopic(ctx, topic)
	if err != nil {
		m.quota.Release()
		return ev, err
	}
	deliveries := make([]types.Delivery, 0, len(routes))
	for _, r := range routes {
		d := types.Delivery{
			ID:      m.deliveryID(ev.ID, r.Sink),
			EventID: ev.ID,
			Topic:   topic,
			Sink:    r.Sink,
			Status:  types.StatusPending,
			Tries:   0,
			Created: now,
			Updated: now,
		}
		deliveries = append(deliveries, d)
	}
	pb := publishBody{Event: ev, Deliveries: deliveries}
	raw, _ := marshal(pb)
	m.mu.Lock()
	werr := m.wal.Append(wal.Record{Op: "publish", Body: raw, Stamp: now})
	m.mu.Unlock()
	if werr != nil {
		return ev, werr
	}
	if err := m.db.PutEvent(ctx, ev); err != nil {
		return ev, err
	}
	for _, d := range deliveries {
		if err := m.db.PutDelivery(ctx, d); err != nil {
			return ev, err
		}
	}
	m.metric.Inc("publish")
	m.events.Publish(eventOf("publish", ev.ID, topic))
	m.deliver(ctx, ev, deliveries)
	return ev, nil
}

func (m *Mesh) deliver(ctx context.Context, ev types.Event, deliveries []types.Delivery) []types.Delivery {
	out := make([]types.Delivery, 0, len(deliveries))
	for _, d := range deliveries {
		if err := ctx.Err(); err != nil {
			break
		}
		updated := m.attempt(ctx, ev, d)
		out = append(out, updated)
	}
	return out
}

func (m *Mesh) attempt(ctx context.Context, ev types.Event, d types.Delivery) types.Delivery {
	payload := sink.Payload{ID: d.ID, Topic: ev.Topic, Body: ev.Body, Stamp: ev.Stamp}
	resp, err := m.sink.Deliver(ctx, d.Sink, payload)
	d.Updated = m.now()
	if err != nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
		d.Tries++
		d.LastError = errString(err)
		if policy.ShouldDead(d.Tries, m.maxTry) {
			d.Status = types.StatusDead
			m.metric.Inc("dead")
			m.events.Publish(eventOf("dead", d.ID, d.Sink))
		} else {
			d.Status = types.StatusFailed
		}
	} else {
		d.Status = types.StatusSent
		d.LastError = ""
		m.metric.Inc("sent")
	}
	body, _ := marshal(d)
	m.mu.Lock()
	_ = m.wal.Append(record("deliver", body, d.Updated, m))
	m.mu.Unlock()
	_ = m.db.PutDelivery(ctx, d)
	return d
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func (m *Mesh) GetEvent(ctx context.Context, id string) (types.Event, error) {
	return m.db.GetEvent(ctx, id)
}

func (m *Mesh) ListEvents(ctx context.Context, limit int) ([]types.Event, error) {
	return m.db.ListEvents(ctx, limit)
}

func (m *Mesh) EventDetail(ctx context.Context, id string) (store.EventDetail, error) {
	return m.db.EventDetail(ctx, id)
}
