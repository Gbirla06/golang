// Phase 2, Exercise 5: Operators
//
// Go supports arithmetic, comparison, logical, bitwise, and assignment operators.
//
// Run:  go run 05_operators.go

//go:build ignore
package main

import "fmt"

func main() {
	// ── Arithmetic Operators ──
	fmt.Println("=== Arithmetic Operators ===")
	a, b := 17, 5
	fmt.Printf("%d + %d = %d\n", a, b, a+b)
	fmt.Printf("%d - %d = %d\n", a, b, a-b)
	fmt.Printf("%d * %d = %d\n", a, b, a*b)
	fmt.Printf("%d / %d = %d  (integer division, truncates)\n", a, b, a/b)
	fmt.Printf("%d %% %d = %d (modulo/remainder)\n", a, b, a%b)

	// Float division gives decimal result
	fa, fb := 17.0, 5.0
	fmt.Printf("%.1f / %.1f = %.2f (float division)\n", fa, fb, fa/fb)

	// Increment/decrement (statements, not expressions in Go)
	counter := 0
	counter++ // counter = counter + 1
	counter++
	counter++
	fmt.Printf("\nAfter 3 increments: %d\n", counter)
	counter-- // counter = counter - 1
	fmt.Printf("After 1 decrement:  %d\n", counter)
	// Note: Go does NOT have ++counter or --counter (prefix form)
	// Note: You can't do: x = counter++ (it's a statement, not expression)

	// ── Comparison Operators ──
	fmt.Println("\n=== Comparison Operators ===")
	x, y := 10, 20
	fmt.Printf("%d == %d : %t\n", x, y, x == y)
	fmt.Printf("%d != %d : %t\n", x, y, x != y)
	fmt.Printf("%d <  %d : %t\n", x, y, x < y)
	fmt.Printf("%d >  %d : %t\n", x, y, x > y)
	fmt.Printf("%d <= %d : %t\n", x, y, x <= y)
	fmt.Printf("%d >= %d : %t\n", x, y, x >= y)

	// String comparison (lexicographic)
	fmt.Printf("\n\"apple\" < \"banana\" : %t\n", "apple" < "banana")
	fmt.Printf("\"Go\" == \"Go\"      : %t\n", "Go" == "Go")

	// ── Logical Operators ──
	fmt.Println("\n=== Logical Operators ===")
	p, q := true, false
	fmt.Printf("%t && %t = %t (AND)\n", p, q, p && q)
	fmt.Printf("%t || %t = %t (OR)\n", p, q, p || q)
	fmt.Printf("!%t = %t (NOT)\n", p, !p)

	// Short-circuit evaluation
	// Go won't evaluate the right side if the left side determines the result
	age := 25
	hasLicense := true
	canDrive := age >= 18 && hasLicense // both must be true
	canEnter := age >= 21 || hasLicense // at least one true
	fmt.Printf("\nAge: %d, License: %t\n", age, hasLicense)
	fmt.Printf("Can drive (age>=18 AND license): %t\n", canDrive)
	fmt.Printf("Can enter (age>=21 OR license):  %t\n", canEnter)

	// ── Bitwise Operators ──
	fmt.Println("\n=== Bitwise Operators ===")
	m, n := 12, 10 // 1100, 1010
	fmt.Printf("m = %d (%04b)\n", m, m)
	fmt.Printf("n = %d (%04b)\n", n, n)
	fmt.Printf("m & n  = %d (%04b)  AND\n", m&n, m&n)
	fmt.Printf("m | n  = %d (%04b)  OR\n", m|n, m|n)
	fmt.Printf("m ^ n  = %d (%04b)  XOR\n", m^n, m^n)
	fmt.Printf("m &^ n = %d (%04b)  AND NOT (bit clear)\n", m&^n, m&^n)
	fmt.Printf("m << 2 = %d (%06b)  Left shift\n", m<<2, m<<2)
	fmt.Printf("m >> 1 = %d (%04b)  Right shift\n", m>>1, m>>1)

	// ── Assignment Operators ──
	fmt.Println("\n=== Assignment Operators ===")
	v := 100
	fmt.Printf("v = %d\n", v)
	v += 10
	fmt.Printf("v += 10 -> %d\n", v)
	v -= 5
	fmt.Printf("v -= 5  -> %d\n", v)
	v *= 2
	fmt.Printf("v *= 2  -> %d\n", v)
	v /= 3
	fmt.Printf("v /= 3  -> %d\n", v)
	v %= 7
	fmt.Printf("v %%= 7  -> %d\n", v)
}
