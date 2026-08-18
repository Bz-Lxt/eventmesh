package catalog

var Statuses = []string{"pending", "sent", "acked", "failed", "dead"}

func KnownStatus(name string) bool {
	for _, s := range Statuses {
		if s == name {
			return true
		}
	}
	return false
}

var Ops = []string{"publish", "bind", "ack", "retry", "deliver", "dead"}

func KnownOp(name string) bool {
	for _, o := range Ops {
		if o == name {
			return true
		}
	}
	return false
}
