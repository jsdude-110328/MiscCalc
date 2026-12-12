package src

func fibbo() func() int64 {
	a, b := int64(0), int64(1)
	return func() int64 {
		a, b = b, a+b
		return a
	}
}

func factorial() func() int64 {
	a, result := int64(0), int64(1)

	return func() int64 {
		if a > 0 {
			result *= a
		}
		res := result
		a++
		return res
	}
}
