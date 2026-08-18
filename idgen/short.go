package idgen

import "github.com/Bz-Lxt/eventmesh/digest"

func HashID(prefix, body string) string {
	return digest.SumString(prefix + "|" + body)
}

func EventID(topic, body string) string {
	return HashID("evt|"+topic, body)
}

func RouteID(topic, sink string) string {
	return HashID("rte|"+topic, sink)
}

func DeliveryID(eventID, sink string) string {
	return HashID("dlv|"+eventID, sink)
}

func ShortHash(body string) string {
	return digest.Short(digest.SumString(body), 12)
}
