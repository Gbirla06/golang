// Phase 3, Exercise 1: if / else if / else
//
// Go's if statement:
//   - No parentheses around the condition (unlike C/Java)
//   - Braces {} are always required
//   - Supports an optional init statement before the condition
//
// Run:  go run 01_if_else.go

//go:build ignore
package main

import (
	"fmt"
	"math"
)

func main() {
	// ── Basic if/else ──
	fmt.Println("=== Basic if/else ===")
	age := 20

	if age >= 18 {
		fmt.Println("You are an adult")
	} else {
		fmt.Println("You are a minor")
	}

	// ── if / else if / else chain ──
	fmt.Println("\n=== Grade Calculator ===")
	score := 85

	if score >= 90 {
		fmt.Println("Grade: A")
	} else if score >= 80 {
		fmt.Println("Grade: B")
	} else if score >= 70 {
		fmt.Println("Grade: C")
	} else if score >= 60 {
		fmt.Println("Grade: D")
	} else {
		fmt.Println("Grade: F")
	}

	// ── if with init statement (unique to Go) ──
	// The variable declared in init is scoped to the if/else block
	fmt.Println("\n=== if with Init Statement ===")
	if x := 10 * 2; x > 15 {
		fmt.Printf("x = %d, which is greater than 15\n", x)
	} else {
		fmt.Printf("x = %d, which is 15 or less\n", x)
	}
	// x is NOT accessible here -- it's scoped to the if block

	// Common pattern: checking errors
	if result := math.Sqrt(16); result == 4 {
		fmt.Printf("sqrt(16) = %.0f ✓\n", result)
	}

	// ── Nested if ──
	fmt.Println("\n=== Nested if ===")
	username := "admin"
	password := "secret123"

	if username == "admin" {
		if password == "secret123" {
			fmt.Println("Login successful!")
		} else {
			fmt.Println("Wrong password!")
		}
	} else {
		fmt.Println("Unknown user!")
	}

	// ── Multiple conditions ──
	fmt.Println("\n=== Multiple Conditions ===")
	temperature := 25
	humidity := 60

	if temperature > 30 && humidity > 70 {
		fmt.Println("Hot and humid")
	} else if temperature > 30 {
		fmt.Println("Hot but dry")
	} else if temperature > 20 && humidity < 70 {
		fmt.Println("Nice weather!")
	} else {
		fmt.Println("Cool weather")
	}

	// ── Practical: Number classifier ──
	fmt.Println("\n=== Number Classifier ===")
	numbers := []int{-5, 0, 7, -12, 42, 0, -1, 100}
	for _, n := range numbers {
		if n > 0 {
			if n%2 == 0 {
				fmt.Printf("%3d: positive even\n", n)
			} else {
				fmt.Printf("%3d: positive odd\n", n)
			}
		} else if n < 0 {
			fmt.Printf("%3d: negative\n", n)
		} else {
			fmt.Printf("%3d: zero\n", n)
		}
	}
}
