package shard

func Split(topic string, shards int) []string {
	if shards <= 0 {
		return []string{topic}
	}
	out := make([]string, shards)
	for i := 0; i < shards; i++ {
		out[i] = topic + "-" + indexTag(i)
	}
	return out
}

func indexTag(i int) string {
	const digits = "0123456789abcdefghijklmnopqrstuvwxyz"
	if i < 0 {
		i = -i
	}
	if i < len(digits) {
		return string(digits[i])
	}
	buf := make([]byte, 0, 4)
	for i > 0 {
		buf = append(buf, digits[i%len(digits)])
		i /= len(digits)
	}
	return string(buf)
}
