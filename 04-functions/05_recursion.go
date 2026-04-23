// Phase 4, Exercise 5: Recursion
//
// A function that calls itself. Must have a base case to stop.
//
// Run:  go run 05_recursion.go

//go:build ignore
package main

import "fmt"

// Factorial: n! = n * (n-1) * ... * 1
func factorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * factorial(n-1)
}

// Fibonacci: 0, 1, 1, 2, 3, 5, 8, 13, ...
func fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return fibonacci(n-1) + fibonacci(n-2)
}

// Power: base^exp
func power(base, exp int) int {
	if exp == 0 {
		return 1
	}
	return base * power(base, exp-1)
}

// Sum of digits: 1234 -> 1+2+3+4 = 10
func sumOfDigits(n int) int {
	if n < 0 {
		n = -n
	}
	if n < 10 {
		return n
	}
	return n%10 + sumOfDigits(n/10)
}

// GCD (Greatest Common Divisor) using Euclid's algorithm
func gcd(a, b int) int {
	if b == 0 {
		return a
	}
	return gcd(b, a%b)
}

// Tower of Hanoi
func hanoi(n int, from, to, aux string) {
	if n == 1 {
		fmt.Printf("  Move disk 1 from %s to %s\n", from, to)
		return
	}
	hanoi(n-1, from, aux, to)
	fmt.Printf("  Move disk %d from %s to %s\n", n, from, to)
	hanoi(n-1, aux, to, from)
}

// Binary search (recursive)
func binarySearch(arr []int, target, low, high int) int {
	if low > high {
		return -1
	}
	mid := (low + high) / 2
	if arr[mid] == target {
		return mid
	} else if arr[mid] < target {
		return binarySearch(arr, target, mid+1, high)
	}
	return binarySearch(arr, target, low, mid-1)
}

func main() {
	// ── Factorial ──
	fmt.Println("=== Factorial ===")
	for i := 0; i <= 10; i++ {
		fmt.Printf("%2d! = %d\n", i, factorial(i))
	}

	// ── Fibonacci ──
	fmt.Println("\n=== Fibonacci ===")
	fmt.Print("First 15: ")
	for i := 0; i < 15; i++ {
		fmt.Printf("%d ", fibonacci(i))
	}
	fmt.Println()

	// ── Power ──
	fmt.Println("\n=== Power ===")
	fmt.Printf("2^10 = %d\n", power(2, 10))
	fmt.Printf("3^5  = %d\n", power(3, 5))

	// ── Sum of digits ──
	fmt.Println("\n=== Sum of Digits ===")
	fmt.Printf("sumOfDigits(1234)  = %d\n", sumOfDigits(1234))
	fmt.Printf("sumOfDigits(99999) = %d\n", sumOfDigits(99999))

	// ── GCD ──
	fmt.Println("\n=== GCD ===")
	fmt.Printf("gcd(48, 18) = %d\n", gcd(48, 18))
	fmt.Printf("gcd(100, 75) = %d\n", gcd(100, 75))

	// ── Tower of Hanoi ──
	fmt.Println("\n=== Tower of Hanoi (3 disks) ===")
	hanoi(3, "A", "C", "B")

	// ── Binary search ──
	fmt.Println("\n=== Binary Search ===")
	sorted := []int{2, 5, 8, 12, 16, 23, 38, 56, 72, 91}
	fmt.Println("Array:", sorted)
	targets := []int{23, 72, 1, 91}
	for _, t := range targets {
		idx := binarySearch(sorted, t, 0, len(sorted)-1)
		if idx >= 0 {
			fmt.Printf("  Found %d at index %d\n", t, idx)
		} else {
			fmt.Printf("  %d not found\n", t)
		}
	}
}
