package shard

import (
	"hash/fnv"
)

func Of(key string, shards int) int {
	if shards <= 0 {
		return 0
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return int(h.Sum32()) % shards
}

func Bucket(key string, shards int) int {
	return Of(key, shards)
}
