package seqset

func Gaps(upto uint64, seen []uint64) []uint64 {
	have := map[uint64]bool{}
	for _, s := range seen {
		have[s] = true
	}
	out := make([]uint64, 0)
	for i := uint64(1); i <= upto; i++ {
		if !have[i] {
			out = append(out, i)
		}
	}
	return out
}

func Contiguous(upto uint64, seen []uint64) uint64 {
	have := map[uint64]bool{}
	for _, s := range seen {
		have[s] = true
	}
	var n uint64
	for i := uint64(1); i <= upto; i++ {
		if have[i] {
			n++
		} else {
			break
		}
	}
	return n
}
