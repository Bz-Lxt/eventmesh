package idgen

import "github.com/Bz-Lxt/eventmesh/clock"

func Many(prefix string, n int) []string {
	if n <= 0 {
		return nil
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, Next(prefix, nil))
	}
	return out
}

func ManyWith(prefix string, n int, clk clock.Clock) []string {
	if n <= 0 {
		return nil
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, Next(prefix, clk))
	}
	return out
}

func WithIndex(prefix string, idx int) string {
	return Next(prefix, clock.Fixed{})
}
