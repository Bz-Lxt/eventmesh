package deadline

import "time"

type Box struct {
	items map[string]time.Time
}

func NewBox() *Box {
	return &Box{items: map[string]time.Time{}}
}

func (b *Box) Set(key string, at time.Time) {
	b.items[key] = at
}

func (b *Box) Due(key string, now time.Time) bool {
	at, ok := b.items[key]
	if !ok {
		return false
	}
	return !now.Before(at)
}

func (b *Box) Forget(key string) {
	delete(b.items, key)
}

func (b *Box) Size() int { return len(b.items) }
