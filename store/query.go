package store

import (
	"context"

	"github.com/Bz-Lxt/eventmesh/types"
)

type EventDetail struct {
	Event      types.Event
	Deliveries []types.Delivery
}

func (db *DB) EventDetail(ctx context.Context, id string) (EventDetail, error) {
	e, err := db.GetEvent(ctx, id)
	if err != nil {
		return EventDetail{}, err
	}
	dlvs, err := db.ListDeliveriesByEvent(ctx, id)
	if err != nil {
		return EventDetail{}, err
	}
	return EventDetail{Event: e, Deliveries: dlvs}, nil
}

func (db *DB) Recent(ctx context.Context, limit int) ([]types.Event, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT id,topic,body,stamp,created FROM events ORDER BY created DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Event
	for rows.Next() {
		var e types.Event
		if err := rows.Scan(&e.ID, &e.Topic, &e.Body, &e.Stamp, &e.Created); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (db *DB) RecentDeliveries(ctx context.Context, limit int) ([]types.Delivery, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT id,event_id,topic,sink,status,tries,last_error,created,updated FROM deliveries ORDER BY updated DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDeliveries(rows)
}

func (db *DB) Dead(ctx context.Context) ([]types.Delivery, error) {
	return db.ListDeliveriesByStatus(ctx, types.StatusDead)
}

func (db *DB) Pending(ctx context.Context) ([]types.Delivery, error) {
	return db.ListDeliveriesByStatus(ctx, types.StatusPending)
}

func (db *DB) Failed(ctx context.Context) ([]types.Delivery, error) {
	return db.ListDeliveriesByStatus(ctx, types.StatusFailed)
}

func (db *DB) Sent(ctx context.Context) ([]types.Delivery, error) {
	return db.ListDeliveriesByStatus(ctx, types.StatusSent)
}
