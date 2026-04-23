// Phase 8, Exercise 1: Error Handling Basics
//
// Go handles errors explicitly -- no try/catch/finally.
// The `error` interface: type error interface { Error() string }
//
// Convention: return error as the last return value.
// The caller checks: if err != nil { handle it }
//
// Run:  go run 01_errors_basics.go

package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
)

// ── Creating errors ──

// errors.New -- for simple static error messages
var ErrDivideByZero = errors.New("cannot divide by zero")

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivideByZero
	}
	return a / b, nil
}

// fmt.Errorf -- for formatted error messages with context
func sqrt(x float64) (float64, error) {
	if x < 0 {
		return 0, fmt.Errorf("cannot take square root of negative number: %f", x)
	}
	return math.Sqrt(x), nil
}

// Function that can fail in multiple ways
func parseAge(input string) (int, error) {
	age, err := strconv.Atoi(input)
	if err != nil {
		return 0, fmt.Errorf("invalid age format: %q", input)
	}
	if age < 0 {
		return 0, fmt.Errorf("age cannot be negative: %d", age)
	}
	if age > 150 {
		return 0, fmt.Errorf("age seems unrealistic: %d", age)
	}
	return age, nil
}

func main() {
	fmt.Println("=== Basic Error Handling ===")

	// Always check for errors!
	result, err := divide(10, 3)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("10 / 3 = %.4f\n", result)
	}

	result, err = divide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	}

	// ── Comparing sentinel errors ──
	fmt.Println("\n=== Sentinel Errors ===")
	_, err = divide(5, 0)
	if err == ErrDivideByZero {
		fmt.Println("Caught: division by zero")
	}
	if errors.Is(err, ErrDivideByZero) {
		fmt.Println("errors.Is also works!")
	}

	// ── Formatted errors ──
	fmt.Println("\n=== Formatted Errors ===")
	val, err := sqrt(-4)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("sqrt(-4) =", val)
	}

	val, err = sqrt(16)
	if err == nil {
		fmt.Printf("sqrt(16) = %.0f\n", val)
	}

	// ── Multiple failure modes ──
	fmt.Println("\n=== Parse Age ===")
	testInputs := []string{"25", "abc", "-5", "200", "30"}
	for _, input := range testInputs {
		age, err := parseAge(input)
		if err != nil {
			fmt.Printf("  %q -> Error: %v\n", input, err)
		} else {
			fmt.Printf("  %q -> Age: %d\n", input, age)
		}
	}

	// ── Chaining errors in a pipeline ──
	fmt.Println("\n=== Error Pipeline ===")
	result, err = processCalculation("16", "4")
	if err != nil {
		fmt.Println("Pipeline error:", err)
	} else {
		fmt.Printf("Result: %.2f\n", result)
	}

	result, err = processCalculation("16", "0")
	if err != nil {
		fmt.Println("Pipeline error:", err)
	}

	result, err = processCalculation("abc", "4")
	if err != nil {
		fmt.Println("Pipeline error:", err)
	}
}

func processCalculation(aStr, bStr string) (float64, error) {
	a, err := strconv.ParseFloat(aStr, 64)
	if err != nil {
		return 0, fmt.Errorf("parsing first number: %v", err)
	}

	b, err := strconv.ParseFloat(bStr, 64)
	if err != nil {
		return 0, fmt.Errorf("parsing second number: %v", err)
	}

	result, err := divide(a, b)
	if err != nil {
		return 0, fmt.Errorf("division failed: %v", err)
	}

	return result, nil
}
