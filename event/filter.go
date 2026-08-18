package event

func FilterKind(evs []Event, kind string) []Event {
	out := make([]Event, 0, len(evs))
	for _, ev := range evs {
		if ev.Kind == kind {
			out = append(out, ev)
		}
	}
	return out
}

func FilterNote(evs []Event, note string) []Event {
	out := make([]Event, 0, len(evs))
	for _, ev := range evs {
		if ev.Note == note {
			out = append(out, ev)
		}
	}
	return out
}

func KindsInOrder(evs []Event) []string {
	out := make([]string, 0, len(evs))
	seen := map[string]bool{}
	for _, ev := range evs {
		if !seen[ev.Kind] {
			seen[ev.Kind] = true
			out = append(out, ev.Kind)
		}
	}
	return out
}

func IDsOf(evs []Event) []string {
	out := make([]string, 0, len(evs))
	for _, ev := range evs {
		out = append(out, ev.ID)
	}
	return out
}
