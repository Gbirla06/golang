// Phase 2, Exercise 3: Type Conversions
//
// Go does NOT do implicit type conversions. You must be explicit.
// Syntax: targetType(value)
//
// Run:  go run 03_type_conversions.go

//go:build ignore
package main

import (
	"fmt"
	"strconv"
)

func main() {
	// ── Numeric conversions ──
	fmt.Println("=== Numeric Conversions ===")

	var myInt int = 42
	var myFloat float64 = float64(myInt) // int -> float64
	var backToInt int = int(myFloat)     // float64 -> int (truncates!)

	fmt.Printf("int %d -> float64 %f\n", myInt, myFloat)
	fmt.Printf("float64 %f -> int %d\n", myFloat, backToInt)

	// Truncation warning!
	pi := 3.99
	truncated := int(pi) // becomes 3, NOT 4 (no rounding!)
	fmt.Printf("\nfloat64 %.2f -> int %d (truncated, not rounded!)\n", pi, truncated)

	// Between integer sizes
	var big int64 = 1000
	var small int8 = int8(big) // OVERFLOW! 1000 doesn't fit in int8
	fmt.Printf("\nint64 %d -> int8 %d (overflow!)\n", big, small)

	// ── String <-> Number conversions ──
	fmt.Println("\n=== String <-> Number (strconv package) ===")

	// int to string
	num := 42
	str := strconv.Itoa(num) // "Integer to ASCII"
	fmt.Printf("int %d -> string %q\n", num, str)

	// string to int
	parsed, err := strconv.Atoi("123") // "ASCII to Integer"
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("string %q -> int %d\n", "123", parsed)
	}

	// What happens with invalid input?
	_, err = strconv.Atoi("hello")
	if err != nil {
		fmt.Println("Error parsing 'hello':", err)
	}

	// float to string
	floatStr := strconv.FormatFloat(3.14159, 'f', 2, 64) // 2 decimal places
	fmt.Printf("float64 3.14159 -> string %q\n", floatStr)

	// string to float
	parsedFloat, err := strconv.ParseFloat("3.14", 64)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("string %q -> float64 %f\n", "3.14", parsedFloat)
	}

	// bool to string
	boolStr := strconv.FormatBool(true)
	fmt.Printf("bool true -> string %q\n", boolStr)

	// string to bool
	parsedBool, _ := strconv.ParseBool("true")
	fmt.Printf("string %q -> bool %t\n", "true", parsedBool)

	// ── Sprintf for quick number-to-string ──
	fmt.Println("\n=== Quick conversion with Sprintf ===")
	quick := fmt.Sprintf("I am %d years old and %.1f feet tall", 30, 5.9)
	fmt.Println(quick)

	// ── Rune/byte conversions ──
	fmt.Println("\n=== Rune/Byte Conversions ===")
	charA := 'A'
	fmt.Printf("rune 'A' -> int: %d\n", int(charA))
	fmt.Printf("int 65 -> string: %s\n", string(65))
	fmt.Printf("int 65 -> rune -> char: %c\n", rune(65))
}
