package store

import (
	"context"
	"database/sql"

	"github.com/Bz-Lxt/eventmesh/types"
)

func (db *DB) PutEvent(ctx context.Context, e types.Event) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO events(id,topic,body,stamp,created)
		VALUES(?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
			topic=excluded.topic, body=excluded.body, stamp=excluded.stamp, created=excluded.created`,
		e.ID, e.Topic, e.Body, e.Stamp, e.Created)
	return err
}

func (db *DB) GetEvent(ctx context.Context, id string) (types.Event, error) {
	var e types.Event
	err := db.sql.QueryRowContext(ctx, `SELECT id,topic,body,stamp,created FROM events WHERE id=?`, id).
		Scan(&e.ID, &e.Topic, &e.Body, &e.Stamp, &e.Created)
	if err == sql.ErrNoRows {
		return e, types.ErrNotFound
	}
	return e, err
}

func (db *DB) ListEvents(ctx context.Context, limit int) ([]types.Event, error) {
	if limit <= 0 {
		limit = 100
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

func (db *DB) ListEventsByTopic(ctx context.Context, topic string, limit int) ([]types.Event, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT id,topic,body,stamp,created FROM events WHERE topic=? ORDER BY created DESC LIMIT ?`, topic, limit)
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

func (db *DB) CountEvents(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM events`).Scan(&n)
	return n, err
}

func (db *DB) CountEventsByTopic(ctx context.Context, topic string) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM events WHERE topic=?`, topic).Scan(&n)
	return n, err
}
