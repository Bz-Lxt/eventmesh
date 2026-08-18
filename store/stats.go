package store

import "context"

type Stats struct {
	Events     int `json:"events"`
	Routes     int `json:"routes"`
	Pending    int `json:"pending"`
	Sent       int `json:"sent"`
	Acked      int `json:"acked"`
	Failed     int `json:"failed"`
	Dead       int `json:"dead"`
	Deliveries int `json:"deliveries"`
}

func (db *DB) Stats(ctx context.Context) (Stats, error) {
	var s Stats
	var err error
	if s.Events, err = db.CountEvents(ctx); err != nil {
		return s, err
	}
	if s.Routes, err = db.CountRoutes(ctx); err != nil {
		return s, err
	}
	if s.Pending, err = db.CountDeliveriesByStatus(ctx, "pending"); err != nil {
		return s, err
	}
	if s.Sent, err = db.CountDeliveriesByStatus(ctx, "sent"); err != nil {
		return s, err
	}
	if s.Acked, err = db.CountDeliveriesByStatus(ctx, "acked"); err != nil {
		return s, err
	}
	if s.Failed, err = db.CountDeliveriesByStatus(ctx, "failed"); err != nil {
		return s, err
	}
	if s.Dead, err = db.CountDeliveriesByStatus(ctx, "dead"); err != nil {
		return s, err
	}
	s.Deliveries = s.Pending + s.Sent + s.Acked + s.Failed + s.Dead
	return s, nil
}

type TopicCount struct {
	Topic string `json:"topic"`
	Count int    `json:"count"`
}

func (db *DB) TopTopics(ctx context.Context, limit int) ([]TopicCount, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT topic, COUNT(1) AS n FROM events GROUP BY topic ORDER BY n DESC, topic ASC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TopicCount
	for rows.Next() {
		var t TopicCount
		if err := rows.Scan(&t.Topic, &t.Count); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

type SinkCount struct {
	Sink  string `json:"sink"`
	Count int    `json:"count"`
}

func (db *DB) TopSinks(ctx context.Context, limit int) ([]SinkCount, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT sink, COUNT(1) AS n FROM deliveries GROUP BY sink ORDER BY n DESC, sink ASC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SinkCount
	for rows.Next() {
		var s SinkCount
		if err := rows.Scan(&s.Sink, &s.Count); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
