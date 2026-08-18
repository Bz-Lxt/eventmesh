package ledger

func CountKind(items []Entry, kind string) int {
	n := 0
	for _, it := range items {
		if it.Kind == kind {
			n++
		}
	}
	return n
}

func FilterKind(items []Entry, kind string) []Entry {
	out := make([]Entry, 0, len(items))
	for _, it := range items {
		if it.Kind == kind {
			out = append(out, it)
		}
	}
	return out
}

func LastOf(items []Entry, kind string) (Entry, bool) {
	for i := len(items) - 1; i >= 0; i-- {
		if items[i].Kind == kind {
			return items[i], true
		}
	}
	return Entry{}, false
}
