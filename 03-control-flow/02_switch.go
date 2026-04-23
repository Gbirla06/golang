// Phase 3, Exercise 2: switch Statement
//
// Go's switch is more powerful than most languages:
//   - No automatic fall-through (no need for break!)
//   - Cases can be expressions, not just constants
//   - Supports init statements
//   - Type switch for interface types
//   - Tagless switch (like if/else chain)
//
// Run:  go run 02_switch.go

//go:build ignore
package main

import (
	"fmt"
	"time"
)

func main() {
	// ── Basic switch ──
	fmt.Println("=== Basic Switch ===")
	day := "Wednesday"

	switch day {
	case "Monday":
		fmt.Println("Start of work week")
	case "Tuesday", "Wednesday", "Thursday": // multiple values in one case
		fmt.Println("Midweek")
	case "Friday":
		fmt.Println("TGIF!")
	case "Saturday", "Sunday":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Unknown day")
	}

	// ── Switch with expressions in cases ──
	fmt.Println("\n=== Switch with Expressions ===")
	hour := time.Now().Hour()
	switch {
	case hour < 6:
		fmt.Println("Night time")
	case hour < 12:
		fmt.Println("Good morning!")
	case hour < 17:
		fmt.Println("Good afternoon!")
	case hour < 21:
		fmt.Println("Good evening!")
	default:
		fmt.Println("Good night!")
	}

	// ── Switch with init statement ──
	fmt.Println("\n=== Switch with Init Statement ===")
	switch today := time.Now().Weekday(); today {
	case time.Saturday, time.Sunday:
		fmt.Printf("Today is %s -- it's the weekend!\n", today)
	default:
		fmt.Printf("Today is %s -- it's a weekday.\n", today)
	}

	// ── Tagless switch (acts like if/else chain) ──
	fmt.Println("\n=== Tagless Switch ===")
	score := 85
	switch {
	case score >= 90:
		fmt.Println("Excellent!")
	case score >= 80:
		fmt.Println("Good job!")
	case score >= 70:
		fmt.Println("Not bad")
	default:
		fmt.Println("Needs improvement")
	}

	// ── fallthrough keyword ──
	// Go does NOT fall through by default. Use `fallthrough` to explicitly do so.
	fmt.Println("\n=== Fallthrough ===")
	num := 3
	switch {
	case num >= 1:
		fmt.Println("num >= 1")
		fallthrough
	case num >= 2:
		fmt.Println("num >= 2")
		fallthrough
	case num >= 3:
		fmt.Println("num >= 3")
	case num >= 4:
		fmt.Println("num >= 4") // NOT reached, fallthrough stops at case 3
	}

	// ── Type switch (used with interfaces) ──
	fmt.Println("\n=== Type Switch ===")
	checkType(42)
	checkType("hello")
	checkType(3.14)
	checkType(true)
	checkType([]int{1, 2, 3})

	// ── Practical: Month days ──
	fmt.Println("\n=== Month Days ===")
	month := "February"
	year := 2024
	var days int

	switch month {
	case "January", "March", "May", "July", "August", "October", "December":
		days = 31
	case "April", "June", "September", "November":
		days = 30
	case "February":
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			days = 29
		} else {
			days = 28
		}
	}
	fmt.Printf("%s %d has %d days\n", month, year, days)
}

func checkType(value interface{}) {
	switch v := value.(type) {
	case int:
		fmt.Printf("  int: %d\n", v)
	case string:
		fmt.Printf("  string: %q (len=%d)\n", v, len(v))
	case float64:
		fmt.Printf("  float64: %f\n", v)
	case bool:
		fmt.Printf("  bool: %t\n", v)
	default:
		fmt.Printf("  unknown type: %T = %v\n", v, v)
	}
}
