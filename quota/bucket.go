package quota

import "sync"

type Bucket struct {
	mu     sync.Mutex
	tokens map[string]int
}

func NewBucket() *Bucket {
	return &Bucket{tokens: map[string]int{}}
}

func (b *Bucket) Take(key string, n int) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	cur := b.tokens[key]
	if n <= 0 {
		return cur
	}
	b.tokens[key] = cur + n
	return b.tokens[key]
}

func (b *Bucket) Get(key string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.tokens[key]
}

func (b *Bucket) Reset(key string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.tokens, key)
}

func (b *Bucket) Keys() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]string, 0, len(b.tokens))
	for k := range b.tokens {
		out = append(out, k)
	}
	return out
}
