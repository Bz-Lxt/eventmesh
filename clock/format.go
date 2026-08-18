package clock

import "time"

func Zone() *time.Location {
	return time.FixedZone("CST", int(Offset.Seconds()))
}

func Format(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(Zone()).Format("2006-01-02 15:04:05")
}

func Parse(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	return time.ParseInLocation("2006-01-02 15:04:05", s, Zone())
}

func Since(now, t time.Time) time.Duration {
	if t.IsZero() || now.IsZero() {
		return 0
	}
	return now.Sub(t)
}

func AddSeconds(t time.Time, sec int) time.Time {
	if sec == 0 {
		return t
	}
	return t.Add(time.Duration(sec) * time.Second)
}

func Before(a, b string) bool {
	if a == "" {
		return true
	}
	if b == "" {
		return false
	}
	return a < b
}

func Max(a, b string) string {
	if Before(a, b) {
		return b
	}
	return a
}
