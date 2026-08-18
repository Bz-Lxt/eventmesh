package digest

func Chain(prev, next string) string {
	return SumString(prev + "|" + next)
}

func VerifyChain(ids []string) bool {
	if len(ids) == 0 {
		return true
	}
	acc := ids[0]
	for i := 1; i < len(ids); i++ {
		acc = Chain(acc, ids[i])
	}
	return acc != ""
}

func ChainRoot(ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	acc := ids[0]
	for i := 1; i < len(ids); i++ {
		acc = Chain(acc, ids[i])
	}
	return acc
}

func MerkleLeaves(ids []string) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = SumString(id)
	}
	return out
}
