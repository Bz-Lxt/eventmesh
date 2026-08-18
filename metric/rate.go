package metric

func Ratio(ok, all int64) float64 {
	if all <= 0 {
		return 0
	}
	return float64(ok) / float64(all)
}

func Percent(ok, all int64) int {
	if all <= 0 {
		return 0
	}
	return int(float64(ok) * 100 / float64(all))
}

func Sum(counts map[string]int64, names ...string) int64 {
	var n int64
	for _, name := range names {
		n += counts[name]
	}
	return n
}

func Merge(a, b map[string]int64) map[string]int64 {
	out := make(map[string]int64, len(a)+len(b))
	for k, v := range a {
		out[k] += v
	}
	for k, v := range b {
		out[k] += v
	}
	return out
}
