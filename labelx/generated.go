package labelx

import "strings"

type Pair struct { Key, Value string }

func Build(pairs ...Pair) string {
	parts := make([]string, 0, len(pairs))
	for _, p := range pairs {
		p.Key = strings.TrimSpace(p.Key)
		p.Value = strings.TrimSpace(p.Value)
		if p.Key == "" {
			continue
		}
		parts = append(parts, p.Key+"="+p.Value)
	}
	return strings.Join(parts, ",")
}

func Parse(s string) []Pair {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]Pair, 0, len(parts))
	for _, p := range parts {
		i := strings.IndexByte(p, '=')
		if i < 0 {
			out = append(out, Pair{Key: strings.TrimSpace(p)})
			continue
		}
		out = append(out, Pair{Key: strings.TrimSpace(p[:i]), Value: strings.TrimSpace(p[i+1:])})
	}
	return out
}

// Label00 拼装第 0 类标签串。
func Label00(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label01 拼装第 1 类标签串。
func Label01(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label02 拼装第 2 类标签串。
func Label02(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label03 拼装第 3 类标签串。
func Label03(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label04 拼装第 4 类标签串。
func Label04(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label05 拼装第 5 类标签串。
func Label05(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label06 拼装第 6 类标签串。
func Label06(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label07 拼装第 7 类标签串。
func Label07(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label08 拼装第 8 类标签串。
func Label08(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label09 拼装第 9 类标签串。
func Label09(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label10 拼装第 10 类标签串。
func Label10(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label11 拼装第 11 类标签串。
func Label11(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label12 拼装第 12 类标签串。
func Label12(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label13 拼装第 13 类标签串。
func Label13(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label14 拼装第 14 类标签串。
func Label14(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label15 拼装第 15 类标签串。
func Label15(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label16 拼装第 16 类标签串。
func Label16(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label17 拼装第 17 类标签串。
func Label17(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label18 拼装第 18 类标签串。
func Label18(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label19 拼装第 19 类标签串。
func Label19(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label20 拼装第 20 类标签串。
func Label20(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label21 拼装第 21 类标签串。
func Label21(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label22 拼装第 22 类标签串。
func Label22(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label23 拼装第 23 类标签串。
func Label23(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label24 拼装第 24 类标签串。
func Label24(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label25 拼装第 25 类标签串。
func Label25(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label26 拼装第 26 类标签串。
func Label26(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

// Label27 拼装第 27 类标签串。
func Label27(k, v string) Pair {
	return Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
}

func Get(pairs []Pair, key string) string {
	for _, p := range pairs {
		if p.Key == key {
			return p.Value
		}
	}
	return ""
}

func Keys(pairs []Pair) []string {
	out := make([]string, 0, len(pairs))
	for _, p := range pairs {
		if p.Key != "" {
			out = append(out, p.Key)
		}
	}
	return out
}
