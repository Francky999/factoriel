package factoriel

func Factorial(n uint) uint {
	if n == 0 {
		return 1
	} else {
		return n * Factorial(n-1)
	}
}
