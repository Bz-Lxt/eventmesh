package store

import (
	"context"
	"database/sql"

	"github.com/Bz-Lxt/eventmesh/types"
)

func (db *DB) PutDelivery(ctx context.Context, d types.Delivery) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO deliveries(id,event_id,topic,sink,status,tries,last_error,created,updated)
		VALUES(?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
			event_id=excluded.event_id, topic=excluded.topic, sink=excluded.sink,
			status=excluded.status, tries=excluded.tries, last_error=excluded.last_error,
			updated=excluded.updated`,
		d.ID, d.EventID, d.Topic, d.Sink, d.Status, d.Tries, d.LastError, d.Created, d.Updated)
	return err
}

func (db *DB) GetDelivery(ctx context.Context, id string) (types.Delivery, error) {
	var d types.Delivery
	err := db.sql.QueryRowContext(ctx, `SELECT id,event_id,topic,sink,status,tries,last_error,created,updated FROM deliveries WHERE id=?`, id).
		Scan(&d.ID, &d.EventID, &d.Topic, &d.Sink, &d.Status, &d.Tries, &d.LastError, &d.Created, &d.Updated)
	if err == sql.ErrNoRows {
		return d, types.ErrNotFound
	}
	return d, err
}

func (db *DB) ListDeliveriesByEvent(ctx context.Context, eventID string) ([]types.Delivery, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT id,event_id,topic,sink,status,tries,last_error,created,updated FROM deliveries WHERE event_id=? ORDER BY created`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDeliveries(rows)
}

func (db *DB) ListDeliveriesByStatus(ctx context.Context, status string) ([]types.Delivery, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT id,event_id,topic,sink,status,tries,last_error,created,updated FROM deliveries WHERE status=? ORDER BY created`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDeliveries(rows)
}

func (db *DB) ListDeliveries(ctx context.Context, limit int) ([]types.Delivery, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT id,event_id,topic,sink,status,tries,last_error,created,updated FROM deliveries ORDER BY created DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDeliveries(rows)
}

func (db *DB) CountDeliveriesByStatus(ctx context.Context, status string) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM deliveries WHERE status=?`, status).Scan(&n)
	return n, err
}

func scanDeliveries(rows *sql.Rows) ([]types.Delivery, error) {
	var out []types.Delivery
	for rows.Next() {
		var d types.Delivery
		if err := rows.Scan(&d.ID, &d.EventID, &d.Topic, &d.Sink, &d.Status, &d.Tries, &d.LastError, &d.Created, &d.Updated); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
