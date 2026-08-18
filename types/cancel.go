package types

import "context"

func errIsContextCanceled(err error) bool {
	if err == nil {
		return false
	}
	if err == context.Canceled {
		return true
	}
	if err == context.DeadlineExceeded {
		return true
	}
	return false
}
