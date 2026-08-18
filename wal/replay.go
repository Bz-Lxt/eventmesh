package wal

func FilterOp(recs []Record, op string) []Record {
	out := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Op == op {
			out = append(out, rec)
		}
	}
	return out
}

func LastSeq(recs []Record) uint64 {
	var n uint64
	for _, rec := range recs {
		if rec.Seq > n {
			n = rec.Seq
		}
	}
	return n
}

func GroupOp(recs []Record) map[string][]Record {
	out := map[string][]Record{}
	for _, rec := range recs {
		out[rec.Op] = append(out[rec.Op], rec)
	}
	return out
}

func StampsOf(recs []Record) []string {
	out := make([]string, 0, len(recs))
	for _, rec := range recs {
		out = append(out, rec.Stamp)
	}
	return out
}
