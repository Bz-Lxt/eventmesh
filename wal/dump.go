package wal

import "encoding/json"

func DumpJSON(recs []Record) ([]byte, error) {
	return json.Marshal(recs)
}

func CountByOp(recs []Record) map[string]int {
	out := map[string]int{}
	for _, rec := range recs {
		out[rec.Op]++
	}
	return out
}

func OpsInOrder(recs []Record) []string {
	out := make([]string, 0, len(recs))
	seen := map[string]bool{}
	for _, rec := range recs {
		if !seen[rec.Op] {
			seen[rec.Op] = true
			out = append(out, rec.Op)
		}
	}
	return out
}

func IndexBySeq(recs []Record) map[uint64]Record {
	out := map[uint64]Record{}
	for _, rec := range recs {
		out[rec.Seq] = rec
	}
	return out
}
