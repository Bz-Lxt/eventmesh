package wal

import "errors"

var (
	ErrShortFrame = errors.New("short frame")
	ErrBadMagic   = errors.New("bad magic")
	ErrBadLength  = errors.New("length mismatch")
)

func Verify(recs []Record) error {
	seen := map[uint64]bool{}
	for _, rec := range recs {
		if rec.Seq == 0 {
			return errors.New("zero seq")
		}
		if seen[rec.Seq] {
			return errors.New("duplicate seq")
		}
		seen[rec.Seq] = true
	}
	return nil
}

func SplitByOp(recs []Record, op string) ([]Record, []Record) {
	matched := make([]Record, 0)
	rest := make([]Record, 0)
	for _, rec := range recs {
		if rec.Op == op {
			matched = append(matched, rec)
		} else {
			rest = append(rest, rec)
		}
	}
	return matched, rest
}

func Tail(recs []Record, n int) []Record {
	if n <= 0 || len(recs) == 0 {
		return nil
	}
	if n >= len(recs) {
		out := make([]Record, len(recs))
		copy(out, recs)
		return out
	}
	out := make([]Record, n)
	copy(out, recs[len(recs)-n:])
	return out
}
