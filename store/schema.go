package store

const schemaSQL = `
CREATE TABLE IF NOT EXISTS meta(
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS events(
	id TEXT PRIMARY KEY,
	topic TEXT NOT NULL,
	body TEXT NOT NULL,
	stamp TEXT NOT NULL,
	created TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS routes(
	id TEXT PRIMARY KEY,
	topic TEXT NOT NULL,
	sink TEXT NOT NULL,
	active INTEGER NOT NULL,
	created TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS deliveries(
	id TEXT PRIMARY KEY,
	event_id TEXT NOT NULL,
	topic TEXT NOT NULL,
	sink TEXT NOT NULL,
	status TEXT NOT NULL,
	tries INTEGER NOT NULL,
	last_error TEXT NOT NULL DEFAULT '',
	created TEXT NOT NULL,
	updated TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_events_topic ON events(topic);
CREATE INDEX IF NOT EXISTS idx_events_created ON events(created);
CREATE INDEX IF NOT EXISTS idx_routes_topic ON routes(topic);
CREATE INDEX IF NOT EXISTS idx_deliveries_event ON deliveries(event_id);
CREATE INDEX IF NOT EXISTS idx_deliveries_status ON deliveries(status);
CREATE INDEX IF NOT EXISTS idx_deliveries_sink ON deliveries(sink);
`
