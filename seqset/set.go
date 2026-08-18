package seqset

type Set struct {
	items map[uint64]struct{}
}

func New() *Set { return &Set{items: map[uint64]struct{}{}} }

func (s *Set) Add(seq uint64) bool {
	if _, ok := s.items[seq]; ok {
		return false
	}
	s.items[seq] = struct{}{}
	return true
}

func (s *Set) Has(seq uint64) bool {
	_, ok := s.items[seq]
	return ok
}

func (s *Set) Size() int { return len(s.items) }

func (s *Set) Remove(seq uint64) { delete(s.items, seq) }

func (s *Set) Max() uint64 {
	var m uint64
	for seq := range s.items {
		if seq > m {
			m = seq
		}
	}
	return m
}

func (s *Set) Min() uint64 {
	first := true
	var m uint64
	for seq := range s.items {
		if first || seq < m {
			m = seq
			first = false
		}
	}
	return m
}
