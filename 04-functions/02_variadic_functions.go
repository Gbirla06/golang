// Phase 4, Exercise 2: Variadic Functions
//
// Variadic functions accept a variable number of arguments.
// Syntax: func name(params ...Type) -- the ... makes it variadic.
// Inside the function, the variadic param is a slice.
//
// Run:  go run 02_variadic_functions.go

//go:build ignore
package main

import "fmt"

// Sum any number of integers
func sum(numbers ...int) int {
	total := 0
	for _, n := range numbers {
		total += n
	}
	return total
}

// Mix regular and variadic params (variadic must be last)
func printInfo(prefix string, values ...interface{}) {
	fmt.Printf("[%s] ", prefix)
	for i, v := range values {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(v)
	}
	fmt.Println()
}

// Find average of numbers
func average(nums ...float64) float64 {
	if len(nums) == 0 {
		return 0
	}
	total := 0.0
	for _, n := range nums {
		total += n
	}
	return total / float64(len(nums))
}

// Join strings with a separator
func joinStrings(sep string, parts ...string) string {
	result := ""
	for i, p := range parts {
		if i > 0 {
			result += sep
		}
		result += p
	}
	return result
}

func main() {
	fmt.Println("=== Variadic Sum ===")
	fmt.Println("sum():", sum())
	fmt.Println("sum(1):", sum(1))
	fmt.Println("sum(1,2,3):", sum(1, 2, 3))
	fmt.Println("sum(1,2,3,4,5):", sum(1, 2, 3, 4, 5))

	// Pass a slice to variadic function with ...
	fmt.Println("\n=== Passing a Slice with ... ===")
	numbers := []int{10, 20, 30, 40}
	fmt.Println("sum(slice...):", sum(numbers...))

	fmt.Println("\n=== Mixed Parameters ===")
	printInfo("DEBUG", "user logged in", "id=42")
	printInfo("ERROR", "connection failed", 500, false)

	fmt.Println("\n=== Average ===")
	fmt.Printf("average(90, 85, 92, 88) = %.2f\n", average(90, 85, 92, 88))
	fmt.Printf("average(100) = %.2f\n", average(100))

	fmt.Println("\n=== Join Strings ===")
	fmt.Println(joinStrings(", ", "Go", "Python", "Rust", "Java"))
	fmt.Println(joinStrings(" -> ", "A", "B", "C"))

	// fmt.Println is itself variadic!
	fmt.Println("\n=== fmt.Println is variadic ===")
	fmt.Println("one", "two", "three", 4, 5.0, true)
}
