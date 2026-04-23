// Phase 3, Hands-on Challenge 2: Prime Number Checker
//
// Demonstrates: for loops, if/else, break, labeled loops, math operations.
//
// Run:  go run 05_prime_checker.go

//go:build ignore
package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println("╔══════════════════════════╗")
	fmt.Println("║    Prime Number Finder   ║")
	fmt.Println("╚══════════════════════════╝")

	// Check individual numbers
	fmt.Println("\n=== Individual Checks ===")
	testNumbers := []int{1, 2, 3, 4, 17, 20, 97, 100}
	for _, n := range testNumbers {
		if isPrime(n) {
			fmt.Printf("%4d is PRIME\n", n)
		} else {
			fmt.Printf("%4d is NOT prime\n", n)
		}
	}

	// Find all primes up to 100
	fmt.Println("\n=== Primes up to 100 ===")
	count := 0
	for n := 2; n <= 100; n++ {
		if isPrime(n) {
			fmt.Printf("%3d ", n)
			count++
			if count%10 == 0 {
				fmt.Println()
			}
		}
	}
	fmt.Printf("\n\nTotal primes found: %d\n", count)

	// Sieve of Eratosthenes (efficient prime finding)
	fmt.Println("\n=== Sieve of Eratosthenes (up to 50) ===")
	sieve(50)
}

func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}
	// Only check odd divisors up to sqrt(n)
	limit := int(math.Sqrt(float64(n)))
	for i := 3; i <= limit; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func sieve(limit int) {
	// true means "is prime" (initially assume all are prime)
	isPrime := make([]bool, limit+1)
	for i := 2; i <= limit; i++ {
		isPrime[i] = true
	}

	// Mark multiples as not prime
	for i := 2; i*i <= limit; i++ {
		if isPrime[i] {
			for j := i * i; j <= limit; j += i {
				isPrime[j] = false
			}
		}
	}

	count := 0
	for i := 2; i <= limit; i++ {
		if isPrime[i] {
			fmt.Printf("%3d ", i)
			count++
		}
	}
	fmt.Printf("\n(%d primes found)\n", count)
}
