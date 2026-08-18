package policy

func BackoffSeconds(tries int) int {
	if tries <= 1 {
		return 1
	}
	n := 1
	for i := 1; i < tries && n < 64; i++ {
		n *= 2
	}
	return n
}

func Jitter(base, salt int) int {
	if base <= 0 {
		return 1
	}
	if salt < 0 {
		salt = -salt
	}
	if base == 1 {
		return base + (salt % 2)
	}
	return base + (salt % base)
}

func NextAttempt(tries int) int {
	return tries + 1
}
