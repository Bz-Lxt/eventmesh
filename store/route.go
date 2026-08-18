package store

import (
	"context"
	"database/sql"

	"github.com/Bz-Lxt/eventmesh/types"
)

func (db *DB) PutRoute(ctx context.Context, r types.Route) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO routes(id,topic,sink,active,created)
		VALUES(?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
			topic=excluded.topic, sink=excluded.sink, active=excluded.active`,
		r.ID, r.Topic, r.Sink, boolToInt(r.Active), r.Created)
	return err
}

func (db *DB) GetRoute(ctx context.Context, id string) (types.Route, error) {
	var r types.Route
	var active int
	err := db.sql.QueryRowContext(ctx, `SELECT id,topic,sink,active,created FROM routes WHERE id=?`, id).
		Scan(&r.ID, &r.Topic, &r.Sink, &active, &r.Created)
	if err == sql.ErrNoRows {
		return r, types.ErrNotFound
	}
	r.Active = active != 0
	return r, err
}

func (db *DB) ListRoutes(ctx context.Context) ([]types.Route, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT id,topic,sink,active,created FROM routes ORDER BY created`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Route
	for rows.Next() {
		var r types.Route
		var active int
		if err := rows.Scan(&r.ID, &r.Topic, &r.Sink, &active, &r.Created); err != nil {
			return nil, err
		}
		r.Active = active != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

func (db *DB) RoutesForTopic(ctx context.Context, topic string) ([]types.Route, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT id,topic,sink,created FROM routes WHERE topic=? AND active=1 ORDER BY created`, topic)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Route
	for rows.Next() {
		var r types.Route
		if err := rows.Scan(&r.ID, &r.Topic, &r.Sink, &r.Created); err != nil {
			return nil, err
		}
		r.Active = true
		out = append(out, r)
	}
	return out, rows.Err()
}

func (db *DB) CountRoutes(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM routes`).Scan(&n)
	return n, err
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
