package digest

import "encoding/json"

func DumpJSON(recs any) ([]byte, error) {
	return json.Marshal(recs)
}

func SumBatch(items []string) []string {
	out := make([]string, len(items))
	for i, s := range items {
		out[i] = SumString(s)
	}
	return out
}

func CountUnique(items []string) int {
	seen := map[string]struct{}{}
	for _, s := range items {
		seen[s] = struct{}{}
	}
	return len(seen)
}

func Dedup(items []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(items))
	for _, s := range items {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
