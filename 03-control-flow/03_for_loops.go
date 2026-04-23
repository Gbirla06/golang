// Phase 3, Exercise 3: for Loops
//
// Go has ONLY the `for` loop -- no while, do-while, or foreach.
// But `for` can do everything:
//   1. Classic three-component for
//   2. While-style (condition only)
//   3. Infinite loop
//   4. for-range (iterate over collections)
//
// Run:  go run 03_for_loops.go

//go:build ignore
package main

import "fmt"

func main() {
	// ── 1. Classic for loop ──
	fmt.Println("=== Classic for ===")
	for i := 0; i < 5; i++ {
		fmt.Printf("i = %d  ", i)
	}
	fmt.Println()

	// ── 2. While-style (condition only) ──
	fmt.Println("\n=== While-style ===")
	count := 1
	for count <= 5 {
		fmt.Printf("count = %d  ", count)
		count++
	}
	fmt.Println()

	// ── 3. Infinite loop (use break to exit) ──
	fmt.Println("\n=== Infinite loop with break ===")
	sum := 0
	for {
		sum++
		if sum >= 10 {
			break
		}
	}
	fmt.Println("Sum reached:", sum)

	// ── 4. for-range over a string ──
	fmt.Println("\n=== Range over string ===")
	for i, ch := range "Go! 🚀" {
		fmt.Printf("  index=%d char=%c\n", i, ch)
	}

	// ── 5. for-range over a slice ──
	fmt.Println("\n=== Range over slice ===")
	fruits := []string{"apple", "banana", "cherry"}
	for index, fruit := range fruits {
		fmt.Printf("  [%d] %s\n", index, fruit)
	}

	// Ignore index with _
	fmt.Println("\nJust values:")
	for _, fruit := range fruits {
		fmt.Printf("  - %s\n", fruit)
	}

	// Just index
	fmt.Println("\nJust indices:")
	for i := range fruits {
		fmt.Printf("  index %d\n", i)
	}

	// ── 6. for-range over a map ──
	fmt.Println("\n=== Range over map ===")
	ages := map[string]int{
		"Alice": 30,
		"Bob":   25,
		"Carol": 35,
	}
	for name, age := range ages {
		fmt.Printf("  %s is %d years old\n", name, age)
	}

	// ── 7. break and continue ──
	fmt.Println("\n=== break and continue ===")
	fmt.Print("Skip even numbers: ")
	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			continue // skip the rest of this iteration
		}
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	fmt.Print("Break at 5: ")
	for i := 1; i <= 10; i++ {
		if i > 5 {
			break // exit the loop entirely
		}
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// ── 8. Labeled loops (break/continue outer loops) ──
	fmt.Println("\n=== Labeled Loops ===")
	fmt.Println("Finding first pair that sums to 10:")
outer:
	for i := 1; i <= 9; i++ {
		for j := 1; j <= 9; j++ {
			if i+j == 10 {
				fmt.Printf("  Found: %d + %d = 10\n", i, j)
				break outer // breaks the OUTER loop
			}
		}
	}

	// ── 9. Nested loops ──
	fmt.Println("\n=== Multiplication Table (1-5) ===")
	fmt.Print("     ")
	for i := 1; i <= 5; i++ {
		fmt.Printf("%4d", i)
	}
	fmt.Println()
	fmt.Println("     " + "--------------------")
	for i := 1; i <= 5; i++ {
		fmt.Printf("%3d |", i)
		for j := 1; j <= 5; j++ {
			fmt.Printf("%4d", i*j)
		}
		fmt.Println()
	}

	// ── 10. Countdown ──
	fmt.Println("\n=== Countdown ===")
	for i := 5; i >= 1; i-- {
		fmt.Printf("%d... ", i)
	}
	fmt.Println("Go!")
}
