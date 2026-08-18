package engine

import (
	"encoding/json"

	"github.com/Bz-Lxt/eventmesh/event"
	"github.com/Bz-Lxt/eventmesh/idgen"
	"github.com/Bz-Lxt/eventmesh/wal"
)

func marshal(v any) ([]byte, error) {
	return json.Marshal(v)
}

func record(op string, body []byte, stamp string, m *Mesh) wal.Record {
	return wal.Record{Op: op, Body: body, Stamp: stamp}
}

func eventOf(kind, id, note string) event.Event {
	return event.Event{Kind: kind, ID: id, Note: note}
}

func (m *Mesh) routeID(topic, sinkURL string) string {
	return idgen.RouteID(topic, sinkURL)
}

func (m *Mesh) eventID(topic, body string) string {
	return idgen.EventID(topic, body)
}

func (m *Mesh) deliveryID(eventID, sinkURL string) string {
	return idgen.DeliveryID(eventID, sinkURL)
}
