// Phase 2, Exercise 4: Constants and iota
//
// Constants are declared with the `const` keyword.
// They must be known at compile time (no function calls allowed).
// `iota` is a special constant generator for enumerations.
//
// Run:  go run 04_constants.go

//go:build ignore
package main

import "fmt"

// Package-level constants
const Pi = 3.14159265358979
const AppName = "GoLearner"

// Block of constants
const (
	MaxRetries  = 3
	TimeoutSecs = 30
	Version     = "1.0.0"
)

// ── iota: Auto-incrementing constant generator ──
// iota starts at 0 and increments by 1 for each constant in the block.

// Days of the week
const (
	Sunday    = iota // 0
	Monday           // 1
	Tuesday          // 2
	Wednesday        // 3
	Thursday         // 4
	Friday           // 5
	Saturday         // 6
)

// Skip a value with blank identifier
const (
	_     = iota // skip 0
	One          // 1
	Two          // 2
	Three        // 3
)

// iota with expressions
const (
	KB = 1 << (10 * (iota + 1)) // 1 << 10 = 1024
	MB                          // 1 << 20 = 1,048,576
	GB                          // 1 << 30 = 1,073,741,824
	TB                          // 1 << 40
)

// Bit flags using iota
const (
	ReadPermission   = 1 << iota // 1  (001)
	WritePermission              // 2  (010)
	ExecutePermission            // 4  (100)
)

// Typed constants (create custom enum-like types)
type Color int

const (
	Red Color = iota
	Green
	Blue
	Yellow
)

func (c Color) String() string {
	names := [...]string{"Red", "Green", "Blue", "Yellow"}
	if c < Red || c > Yellow {
		return "Unknown"
	}
	return names[c]
}

func main() {
	fmt.Println("=== Basic Constants ===")
	fmt.Printf("Pi: %f\n", Pi)
	fmt.Printf("App: %s v%s\n", AppName, Version)
	fmt.Printf("Max retries: %d, Timeout: %ds\n", MaxRetries, TimeoutSecs)

	// Constants are untyped by default -- they adapt to context
	const x = 5
	var f float64 = x // works! x adapts to float64
	var i int = x     // works! x adapts to int
	fmt.Printf("\nUntyped constant x=5 -> float64: %.1f, int: %d\n", f, i)

	fmt.Println("\n=== Days (iota) ===")
	fmt.Printf("Sunday=%d, Monday=%d, Friday=%d, Saturday=%d\n",
		Sunday, Monday, Friday, Saturday)

	fmt.Println("\n=== Skip with _ (iota) ===")
	fmt.Printf("One=%d, Two=%d, Three=%d\n", One, Two, Three)

	fmt.Println("\n=== File Sizes (iota with expressions) ===")
	fmt.Printf("KB = %d\n", KB)
	fmt.Printf("MB = %d\n", MB)
	fmt.Printf("GB = %d\n", GB)
	fmt.Printf("TB = %d\n", TB)

	fmt.Println("\n=== Bit Flags (iota) ===")
	fmt.Printf("Read:    %d (%03b)\n", ReadPermission, ReadPermission)
	fmt.Printf("Write:   %d (%03b)\n", WritePermission, WritePermission)
	fmt.Printf("Execute: %d (%03b)\n", ExecutePermission, ExecutePermission)

	// Combining permissions with bitwise OR
	readWrite := ReadPermission | WritePermission
	fmt.Printf("ReadWrite: %d (%03b)\n", readWrite, readWrite)
	all := ReadPermission | WritePermission | ExecutePermission
	fmt.Printf("All:       %d (%03b)\n", all, all)

	// Checking permissions with bitwise AND
	fmt.Printf("Has read?  %t\n", readWrite&ReadPermission != 0)
	fmt.Printf("Has exec?  %t\n", readWrite&ExecutePermission != 0)

	fmt.Println("\n=== Typed Constants (Color enum) ===")
	myColor := Blue
	fmt.Printf("Color: %s (value: %d)\n", myColor, myColor)
	fmt.Printf("All colors: %s, %s, %s, %s\n", Red, Green, Blue, Yellow)
}
