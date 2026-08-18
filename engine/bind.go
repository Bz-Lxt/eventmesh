package engine

import (
	"context"

	"github.com/Bz-Lxt/eventmesh/config"
	"github.com/Bz-Lxt/eventmesh/textutil"
	"github.com/Bz-Lxt/eventmesh/types"
)

func (m *Mesh) Bind(ctx context.Context, topic, sinkURL string) (types.Route, error) {
	if err := ctx.Err(); err != nil {
		return types.Route{}, types.ErrCanceled
	}
	topic = textutil.Lower(topic)
	if !config.ValidTopic(topic) {
		return types.Route{}, types.ErrInvalid
	}
	if !config.ValidSink(sinkURL) {
		return types.Route{}, types.ErrInvalid
	}
	if !m.quota.Acquire() {
		return types.Route{}, types.ErrQuota
	}
	defer m.quota.Release()

	r := types.Route{
		ID:      m.newID("route"),
		Topic:   topic,
		Sink:    sinkURL,
		Active:  true,
		Created: m.now(),
	}
	body, _ := marshal(r)
	m.mu.Lock()
	werr := m.wal.Append(record("bind", body, r.Created, m))
	m.mu.Unlock()
	if werr != nil {
		return r, werr
	}
	if err := m.db.PutRoute(ctx, r); err != nil {
		return r, err
	}
	m.metric.Inc("bind")
	m.events.Publish(eventOf("bind", r.ID, r.Topic))
	return r, nil
}

func (m *Mesh) Unbind(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	r, err := m.db.GetRoute(ctx, id)
	if err != nil {
		return err
	}
	r.Active = false
	body, _ := marshal(r)
	m.mu.Lock()
	werr := m.wal.Append(record("bind", body, m.now(), m))
	m.mu.Unlock()
	if werr != nil {
		return werr
	}
	return m.db.PutRoute(ctx, r)
}

func (m *Mesh) ListRoutes(ctx context.Context) ([]types.Route, error) {
	return m.db.ListRoutes(ctx)
}
