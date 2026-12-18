package algo

// NaiveIterative menghitung base^exp secara iteratif — kompleksitas O(n).
func NaiveIterative(base float64, exp int) float64 {
	if exp < 0 {
		return 0.0
	}
	result := 1.0
	for i := 0; i < exp; i++ {
		result = result * base
	}
	return result
}

// NaiveRecursive menghitung base^exp secara rekursif — kompleksitas O(n).
func NaiveRecursive(base float64, exp int) float64 {
	if exp <= 0 {
		return 1.0
	}
	return base * NaiveRecursive(base, exp-1)
}

// FastIterative menghitung base^exp dengan binary exponentiation iteratif — kompleksitas O(log n).
func FastIterative(base float64, exp int) float64 {
	if exp < 0 {
		return 0.0
	}
	result := 1.0
	currentBase := base
	n := exp

	for n > 0 {
		if n%2 == 1 {
			result = result * currentBase
		}
		currentBase = currentBase * currentBase
		n = n / 2
	}
	return result
}

// FastRecursive menghitung base^exp dengan binary exponentiation rekursif — kompleksitas O(log n).
func FastRecursive(base float64, exp int) float64 {
	if exp <= 0 {
		return 1.0
	}
	half := FastRecursive(base, exp/2)
	if exp%2 == 0 {
		return half * half
	}
	return base * half * half
}