package engine

import (
	"context"

	"github.com/Bz-Lxt/eventmesh/event"
	"github.com/Bz-Lxt/eventmesh/store"
	"github.com/Bz-Lxt/eventmesh/types"
)

func (m *Mesh) Stats(ctx context.Context) (store.Stats, error) {
	return m.db.Stats(ctx)
}

func (m *Mesh) Metrics() map[string]int64 { return m.metric.Snapshot() }

func (m *Mesh) Events() []event.Event { return m.events.List() }

func (m *Mesh) TopTopics(ctx context.Context, limit int) ([]store.TopicCount, error) {
	return m.db.TopTopics(ctx, limit)
}

func (m *Mesh) TopSinks(ctx context.Context, limit int) ([]store.SinkCount, error) {
	return m.db.TopSinks(ctx, limit)
}

func (m *Mesh) ListEventsByTopic(ctx context.Context, topic string, limit int) ([]types.Event, error) {
	return m.db.ListEventsByTopic(ctx, topic, limit)
}

func (m *Mesh) Recent(ctx context.Context, limit int) ([]store.EventDetail, error) {
	events, err := m.db.Recent(ctx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]store.EventDetail, 0, len(events))
	for _, e := range events {
		dlvs, err := m.db.ListDeliveriesByEvent(ctx, e.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, store.EventDetail{Event: e, Deliveries: dlvs})
	}
	return out, nil
}

func (m *Mesh) RecentDeliveries(ctx context.Context, limit int) ([]types.Delivery, error) {
	if l, err := m.db.RecentDeliveries(ctx, limit); err == nil {
		return l, nil
	}
	return nil, nil
}
