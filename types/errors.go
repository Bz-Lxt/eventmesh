package types

import "errors"

var (
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid")
	ErrQuota    = errors.New("quota")
	ErrCanceled = errors.New("canceled")
	ErrConflict = errors.New("conflict")
	ErrUnreachable = errors.New("unreachable")
)

func IsCancel(err error) bool {
	if err == nil {
		return false
	}
	if err == ErrCanceled {
		return true
	}
	return errIsContextCanceled(err)
}

func IsNotFound(err error) bool { return err == ErrNotFound }
func IsInvalid(err error) bool  { return err == ErrInvalid }
