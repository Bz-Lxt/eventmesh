package types

const (
	StatusPending  = "pending"
	StatusSent     = "sent"
	StatusAcked    = "acked"
	StatusFailed   = "failed"
	StatusDead     = "dead"
)

func KnownStatus(s string) bool {
	switch s {
	case StatusPending, StatusSent, StatusAcked, StatusFailed, StatusDead:
		return true
	default:
		return false
	}
}

func IsTerminal(s string) bool {
	switch s {
	case StatusAcked, StatusDead:
		return true
	default:
		return false
	}
}

func NeedsRetry(s string) bool {
	switch s {
	case StatusPending, StatusFailed, StatusSent:
		return true
	default:
		return false
	}
}
