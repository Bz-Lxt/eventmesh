package deadline

import "time"

type Batch struct {
	started time.Time
	limit   time.Duration
}

func NewBatch(limit time.Duration) *Batch {
	return &Batch{started: time.Now(), limit: limit}
}

func (b *Batch) Remaining() time.Duration {
	if b.limit <= 0 {
		return 0
	}
	used := time.Since(b.started)
	if used >= b.limit {
		return 0
	}
	return b.limit - used
}

func (b *Batch) Expired() bool {
	return b.limit > 0 && time.Since(b.started) >= b.limit
}

func (b *Batch) Age() time.Duration {
	return time.Since(b.started)
}
