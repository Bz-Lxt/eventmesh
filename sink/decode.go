package sink

import (
	"encoding/json"
	"net/http"
)

func jsonDecoder(r *http.Request) *json.Decoder {
	return json.NewDecoder(r.Body)
}

func decodePayload(r *http.Request) (Payload, error) {
	var p Payload
	err := jsonDecoder(r).Decode(&p)
	return p, err
}
