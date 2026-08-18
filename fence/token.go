package fence

import (
	"sync/atomic"
)

type Token struct {
	value uint64
}

func NewToken(start uint64) *Token {
	return &Token{value: start}
}

func (t *Token) Next() uint64 {
	return atomic.AddUint64(&t.value, 1)
}

func (t *Token) Current() uint64 {
	return atomic.LoadUint64(&t.value)
}

func (t *Token) Reset(v uint64) {
	atomic.StoreUint64(&t.value, v)
}
