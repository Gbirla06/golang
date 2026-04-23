// Phase 3, Hands-on Challenge 3: Pattern Printer
//
// Demonstrates: nested loops, string repetition, conditional logic.
//
// Run:  go run 06_pattern_printer.go

//go:build ignore
package main

import "fmt"

func main() {
	fmt.Println("╔══════════════════════════════╗")
	fmt.Println("║      Pattern Printer         ║")
	fmt.Println("╚══════════════════════════════╝")

	n := 5

	// Pattern 1: Right triangle
	fmt.Println("\n=== Right Triangle ===")
	for i := 1; i <= n; i++ {
		for j := 0; j < i; j++ {
			fmt.Print("* ")
		}
		fmt.Println()
	}

	// Pattern 2: Inverted triangle
	fmt.Println("\n=== Inverted Triangle ===")
	for i := n; i >= 1; i-- {
		for j := 0; j < i; j++ {
			fmt.Print("* ")
		}
		fmt.Println()
	}

	// Pattern 3: Pyramid
	fmt.Println("\n=== Pyramid ===")
	for i := 1; i <= n; i++ {
		for j := 0; j < n-i; j++ {
			fmt.Print(" ")
		}
		for j := 0; j < 2*i-1; j++ {
			fmt.Print("*")
		}
		fmt.Println()
	}

	// Pattern 4: Diamond
	fmt.Println("\n=== Diamond ===")
	for i := 1; i <= n; i++ {
		for j := 0; j < n-i; j++ {
			fmt.Print(" ")
		}
		for j := 0; j < 2*i-1; j++ {
			fmt.Print("*")
		}
		fmt.Println()
	}
	for i := n - 1; i >= 1; i-- {
		for j := 0; j < n-i; j++ {
			fmt.Print(" ")
		}
		for j := 0; j < 2*i-1; j++ {
			fmt.Print("*")
		}
		fmt.Println()
	}

	// Pattern 5: Number triangle
	fmt.Println("\n=== Number Triangle ===")
	for i := 1; i <= n; i++ {
		for j := 1; j <= i; j++ {
			fmt.Printf("%d ", j)
		}
		fmt.Println()
	}

	// Pattern 6: Hollow rectangle
	fmt.Println("\n=== Hollow Rectangle ===")
	rows, cols := 5, 10
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			if i == 0 || i == rows-1 || j == 0 || j == cols-1 {
				fmt.Print("* ")
			} else {
				fmt.Print("  ")
			}
		}
		fmt.Println()
	}
}
