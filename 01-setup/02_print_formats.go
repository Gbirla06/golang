// Phase 1, Exercise 2: Print Formatting
//
// Go's fmt package provides several printing functions:
//   - Println: prints with a newline
//   - Printf:  formatted print (like C's printf) -- NO auto newline
//   - Print:   prints without a newline
//   - Sprintf: returns a formatted string (doesn't print)
//
// Run:  go run 02_print_formats.go

//go:build ignore
package main

import "fmt"

func main() {
	name := "Gopher"
	age := 25
	height := 5.9

	// Println -- simplest, adds newline automatically
	fmt.Println("=== Println ===")
	fmt.Println("Hello,", name)
	fmt.Println("Age:", age, "Height:", height)

	// Printf -- formatted output, you control the format
	// Common verbs:
	//   %s = string, %d = integer, %f = float, %v = default format
	//   %T = type, %t = boolean, %q = quoted string, %% = literal %
	fmt.Println("\n=== Printf ===")
	fmt.Printf("Name: %s\n", name)
	fmt.Printf("Age: %d\n", age)
	fmt.Printf("Height: %.1f feet\n", height)
	fmt.Printf("Type of name: %T\n", name)
	fmt.Printf("Type of age: %T\n", age)
	fmt.Printf("Default format: %v, %v, %v\n", name, age, height)
	fmt.Printf("Quoted string: %q\n", name)

	// Sprintf -- returns a formatted string instead of printing
	fmt.Println("\n=== Sprintf ===")
	greeting := fmt.Sprintf("Hi, I'm %s and I'm %d years old.", name, age)
	fmt.Println(greeting)

	// Print -- no newline added
	fmt.Println("\n=== Print ===")
	fmt.Print("This ")
	fmt.Print("is ")
	fmt.Print("on one line.\n")

	// Width and padding
	fmt.Println("\n=== Width & Padding ===")
	fmt.Printf("|%10s|\n", "right")  // right-aligned, width 10
	fmt.Printf("|%-10s|\n", "left")  // left-aligned, width 10
	fmt.Printf("|%010d|\n", 42)      // zero-padded, width 10
	fmt.Printf("|%+d|\n", 42)        // always show sign
	fmt.Printf("|%+d|\n", -42)       // always show sign
}
