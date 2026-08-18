package metric

type Snapshot struct {
	Values map[string]int64
}

func (s *Snapshot) Total() int64 {
	var n int64
	for _, v := range s.Values {
		n += v
	}
	return n
}

func (s *Snapshot) Of(name string) int64 {
	return s.Values[name]
}

func Wrap(c *Counters) *Snapshot {
	return &Snapshot{Values: c.Snapshot()}
}
