// Package mathutils provides basic math utility functions.
//
// This demonstrates how to create a reusable Go package.
// Exported identifiers start with uppercase (public).
// Unexported identifiers start with lowercase (private to the package).
package mathutils

import "math"

// Abs returns the absolute value of x.
func Abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// Max returns the larger of a or b.
func Max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// Min returns the smaller of a or b.
func Min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// Clamp restricts val to the range [min, max].
func Clamp(val, min, max float64) float64 {
	if val < min {
		return min
	}
	if val > max {
		return max
	}
	return val
}

// IsPrime reports whether n is a prime number.
func IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}
	limit := int(math.Sqrt(float64(n)))
	for i := 3; i <= limit; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}

// Factorial returns n! (n factorial). Returns 1 for n <= 1.
func Factorial(n int) int {
	if n <= 1 {
		return 1
	}
	result := 1
	for i := 2; i <= n; i++ {
		result *= i
	}
	return result
}

// GCD returns the greatest common divisor of a and b.
func GCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// LCM returns the least common multiple of a and b.
func LCM(a, b int) int {
	return a / GCD(a, b) * b
}

// unexported helper -- not accessible outside this package
func isEven(n int) bool {
	return n%2 == 0
}
