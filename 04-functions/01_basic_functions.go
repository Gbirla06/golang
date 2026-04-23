// Phase 4, Exercise 1: Basic Functions
//
// Functions in Go:
//   func name(params) returnType { body }
//
// Key features:
//   - Multiple return values
//   - Named return values
//   - Functions are first-class citizens
//
// Run:  go run 01_basic_functions.go

//go:build ignore
package main

import (
	"fmt"
	"math"
)

// Basic function with no params, no return
func sayHello() {
	fmt.Println("Hello from a function!")
}

// Function with parameters
func greet(name string) {
	fmt.Printf("Hello, %s!\n", name)
}

// Function with same-type params (shorthand)
func add(a, b int) int {
	return a + b
}

// Function with different-type params
func describe(name string, age int, height float64) string {
	return fmt.Sprintf("%s is %d years old and %.1f ft tall", name, age, height)
}

// Multiple return values
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return a / b, nil
}

// Multiple return values: min and max
func minMax(numbers []int) (int, int) {
	min, max := numbers[0], numbers[0]
	for _, n := range numbers[1:] {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
	}
	return min, max
}

// Named return values (the returns are pre-declared)
func rectProperties(width, height float64) (area, perimeter float64) {
	area = width * height
	perimeter = 2 * (width + height)
	return // "naked return" -- returns the named values
}

// Function returning multiple values of different types
func userInfo() (string, int, bool) {
	return "Alice", 30, true
}

func main() {
	// ── Basic calls ──
	fmt.Println("=== Basic Function Calls ===")
	sayHello()
	greet("Gopher")

	result := add(3, 5)
	fmt.Println("3 + 5 =", result)

	desc := describe("Alice", 30, 5.6)
	fmt.Println(desc)

	// ── Multiple return values ──
	fmt.Println("\n=== Multiple Return Values ===")
	quotient, err := divide(10, 3)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("10 / 3 = %.4f\n", quotient)
	}

	_, err = divide(10, 0) // ignore the result with _
	if err != nil {
		fmt.Println("Error:", err)
	}

	nums := []int{3, 1, 4, 1, 5, 9, 2, 6}
	min, max := minMax(nums)
	fmt.Printf("Numbers: %v -> Min: %d, Max: %d\n", nums, min, max)

	// ── Named return values ──
	fmt.Println("\n=== Named Return Values ===")
	area, perimeter := rectProperties(5, 3)
	fmt.Printf("Rectangle 5x3: Area=%.1f, Perimeter=%.1f\n", area, perimeter)

	// ── Discarding return values with _ ──
	fmt.Println("\n=== Selective Return Values ===")
	name, _, active := userInfo()
	fmt.Printf("Name: %s, Active: %t\n", name, active)

	// ── Using standard library functions ──
	fmt.Println("\n=== Standard Library Functions ===")
	fmt.Printf("math.Sqrt(144) = %.0f\n", math.Sqrt(144))
	fmt.Printf("math.Pow(2, 10) = %.0f\n", math.Pow(2, 10))
	fmt.Printf("math.Abs(-42) = %.0f\n", math.Abs(-42))
	fmt.Printf("math.Max(10, 20) = %.0f\n", math.Max(10, 20))
	fmt.Printf("math.Ceil(3.2) = %.0f\n", math.Ceil(3.2))
	fmt.Printf("math.Floor(3.8) = %.0f\n", math.Floor(3.8))
}
