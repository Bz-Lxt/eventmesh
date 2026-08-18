package engine

import (
	"context"

	"github.com/Bz-Lxt/eventmesh/types"
)

func (m *Mesh) Ack(ctx context.Context, id string) (types.Delivery, error) {
	if err := ctx.Err(); err != nil {
		return types.Delivery{}, types.ErrCanceled
	}
	d, err := m.db.GetDelivery(ctx, id)
	if err != nil {
		return d, err
	}
	if d.Status == types.StatusAcked {
		return d, nil
	}
	if d.Status == types.StatusDead {
		return d, types.ErrConflict
	}
	d.Status = types.StatusAcked
	d.LastError = ""
	d.Updated = m.now()
	body, _ := marshal(d)
	m.mu.Lock()
	werr := m.wal.Append(record("ack", body, d.Updated, m))
	m.mu.Unlock()
	if werr != nil {
		return d, werr
	}
	if err := m.db.PutDelivery(ctx, d); err != nil {
		return d, err
	}
	m.metric.Inc("ack")
	m.events.Publish(eventOf("ack", d.ID, d.Sink))
	return d, nil
}

func (m *Mesh) Retry(ctx context.Context) ([]types.Delivery, error) {
	if err := ctx.Err(); err != nil {
		return nil, types.ErrCanceled
	}
	candidates, err := m.retryCandidates(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]types.Delivery, 0, len(candidates))
	for _, d := range candidates {
		if err := ctx.Err(); err != nil {
			break
		}
		ev, gerr := m.db.GetEvent(ctx, d.EventID)
		if gerr != nil {
			continue
		}
		updated := m.attempt(ctx, ev, d)
		out = append(out, updated)
	}
	if len(out) > 0 {
		m.metric.Inc("retry")
		m.events.Publish(eventOf("retry", "", ""))
	}
	return out, nil
}

func (m *Mesh) retryCandidates(ctx context.Context) ([]types.Delivery, error) {
	all := []types.Delivery{}
	for _, status := range []string{types.StatusPending, types.StatusFailed, types.StatusSent} {
		items, err := m.db.ListDeliveriesByStatus(ctx, status)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
	}
	return all, nil
}

func (m *Mesh) Dead(ctx context.Context) ([]types.Delivery, error) {
	return m.db.Dead(ctx)
}

func (m *Mesh) ListDeliveriesByEvent(ctx context.Context, eventID string) ([]types.Delivery, error) {
	return m.db.ListDeliveriesByEvent(ctx, eventID)
}

func (m *Mesh) GetDelivery(ctx context.Context, id string) (types.Delivery, error) {
	return m.db.GetDelivery(ctx, id)
}
