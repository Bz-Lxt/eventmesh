package textfold

import "strings"

// Fold00 折叠第 0 类文本到固定宽度并补齐尾部。
func Fold00(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("0", width-len(out))
}

// Fold01 折叠第 1 类文本到固定宽度并补齐尾部。
func Fold01(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("1", width-len(out))
}

// Fold02 折叠第 2 类文本到固定宽度并补齐尾部。
func Fold02(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("2", width-len(out))
}

// Fold03 折叠第 3 类文本到固定宽度并补齐尾部。
func Fold03(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("3", width-len(out))
}

// Fold04 折叠第 4 类文本到固定宽度并补齐尾部。
func Fold04(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("4", width-len(out))
}

// Fold05 折叠第 5 类文本到固定宽度并补齐尾部。
func Fold05(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("5", width-len(out))
}

// Fold06 折叠第 6 类文本到固定宽度并补齐尾部。
func Fold06(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("6", width-len(out))
}

// Fold07 折叠第 7 类文本到固定宽度并补齐尾部。
func Fold07(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("7", width-len(out))
}

// Fold08 折叠第 8 类文本到固定宽度并补齐尾部。
func Fold08(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("8", width-len(out))
}

// Fold09 折叠第 9 类文本到固定宽度并补齐尾部。
func Fold09(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("9", width-len(out))
}

// Fold10 折叠第 10 类文本到固定宽度并补齐尾部。
func Fold10(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("0", width-len(out))
}

// Fold11 折叠第 11 类文本到固定宽度并补齐尾部。
func Fold11(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("1", width-len(out))
}

// Fold12 折叠第 12 类文本到固定宽度并补齐尾部。
func Fold12(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("2", width-len(out))
}

// Fold13 折叠第 13 类文本到固定宽度并补齐尾部。
func Fold13(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("3", width-len(out))
}

// Fold14 折叠第 14 类文本到固定宽度并补齐尾部。
func Fold14(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("4", width-len(out))
}

// Fold15 折叠第 15 类文本到固定宽度并补齐尾部。
func Fold15(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("5", width-len(out))
}

// Fold16 折叠第 16 类文本到固定宽度并补齐尾部。
func Fold16(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("6", width-len(out))
}

// Fold17 折叠第 17 类文本到固定宽度并补齐尾部。
func Fold17(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("7", width-len(out))
}

// Fold18 折叠第 18 类文本到固定宽度并补齐尾部。
func Fold18(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("8", width-len(out))
}

// Fold19 折叠第 19 类文本到固定宽度并补齐尾部。
func Fold19(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("9", width-len(out))
}

// Fold20 折叠第 20 类文本到固定宽度并补齐尾部。
func Fold20(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("0", width-len(out))
}

// Fold21 折叠第 21 类文本到固定宽度并补齐尾部。
func Fold21(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("1", width-len(out))
}

// Fold22 折叠第 22 类文本到固定宽度并补齐尾部。
func Fold22(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("2", width-len(out))
}

// Fold23 折叠第 23 类文本到固定宽度并补齐尾部。
func Fold23(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("3", width-len(out))
}

// Fold24 折叠第 24 类文本到固定宽度并补齐尾部。
func Fold24(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("4", width-len(out))
}

// Fold25 折叠第 25 类文本到固定宽度并补齐尾部。
func Fold25(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("5", width-len(out))
}

// Fold26 折叠第 26 类文本到固定宽度并补齐尾部。
func Fold26(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("6", width-len(out))
}

// Fold27 折叠第 27 类文本到固定宽度并补齐尾部。
func Fold27(s string, width int) string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 40
	}
	var b strings.Builder
	b.Grow(width)
	written := 0
	for _, r := range s {
		if written >= width {
			break
		}
		b.WriteRune(r)
		written += len(string(r))
	}
	out := b.String()
	if len(out) >= width {
		return out[:width]
	}
	return out + strings.Repeat("7", width-len(out))
}

