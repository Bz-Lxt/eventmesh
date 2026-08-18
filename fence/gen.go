package fence

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
)

func Gen(name string, seq uint64) string {
	h := sha256.Sum256([]byte(name + ":" + strconv.FormatUint(seq, 16)))
	return hex.EncodeToString(h[:8])
}

func Verify(name string, seq uint64, token string) bool {
	return Gen(name, seq) == token
}

type Barrier struct {
	want  uint64
	seen  uint64
}

func NewBarrier(want uint64) *Barrier {
	return &Barrier{want: want}
}

func (b *Barrier) Mark() uint64 {
	b.seen++
	return b.seen
}

func (b *Barrier) Ready() bool { return b.seen >= b.want }
