// Phase 4, Exercise 4: defer, panic, and recover
//
// defer:   Schedules a function call to run when the surrounding function returns.
//          Deferred calls execute in LIFO (stack) order.
//          Common use: cleanup (close files, unlock mutexes, etc.)
//
// panic:   Stops normal execution, runs deferred functions, then crashes.
//          Use for unrecoverable errors only.
//
// recover: Catches a panic inside a deferred function. Returns nil if no panic.
//
// Run:  go run 04_defer_panic_recover.go

//go:build ignore
package main

import "fmt"

func main() {
	// ── defer basics ──
	fmt.Println("=== defer Basics ===")
	fmt.Println("1. First")
	defer fmt.Println("4. This runs last (deferred)")
	fmt.Println("2. Second")
	defer fmt.Println("3. This runs second-to-last (deferred)")
	// Output order: 1, 2, 3, 4  (deferred run in LIFO when main returns)

	// ── defer with loop (LIFO order) ──
	fmt.Println("\n=== defer LIFO Order ===")
	fmt.Print("Counting down: ")
	for i := 1; i <= 5; i++ {
		defer fmt.Printf("%d ", i) // pushed onto stack: 1, 2, 3, 4, 5
	}
	// Will print: 5 4 3 2 1 (LIFO)

	// ── Practical defer: simulating file operations ──
	fmt.Println("\n\n=== Practical defer ===")
	processFile()

	// ── defer captures variable values ──
	fmt.Println("\n=== defer and Variables ===")
	x := 10
	defer fmt.Printf("[deferred] x was: %d\n", x) // captures x=10 NOW
	x = 20
	fmt.Printf("x is now: %d\n", x)

	// ── panic and recover ──
	fmt.Println("\n=== panic and recover ===")
	fmt.Println("Before safeDivide")
	result := safeDivide(10, 0) // would panic, but recover catches it
	fmt.Println("After safeDivide, result:", result)

	result = safeDivide(10, 3)
	fmt.Println("10 / 3 =", result)

	// ── recover from panic ──
	fmt.Println("\n=== Recover Example ===")
	safeFunction()
	fmt.Println("Program continues after recovery!")

	// ── Custom panic-recover pattern ──
	fmt.Println("\n=== Must-not-fail Pattern ===")
	value, err := tryOperation(true)
	fmt.Printf("Success: value=%d, err=%v\n", value, err)

	value, err = tryOperation(false)
	fmt.Printf("Failure: value=%d, err=%v\n", value, err)
}

func processFile() {
	fmt.Println("  Opening file...")
	defer fmt.Println("  Closing file (deferred -- always runs)")
	fmt.Println("  Reading data...")
	fmt.Println("  Processing data...")
	// Even if there were an error above, the defer still runs
}

func safeDivide(a, b int) int {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  Recovered from panic: %v\n", r)
		}
	}()
	return a / b // panics if b == 0
}

func safeFunction() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  Caught panic: %v\n", r)
		}
	}()

	fmt.Println("  About to panic...")
	panic("something went terribly wrong!")
	// Code below is unreachable
}

func tryOperation(succeed bool) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("operation failed: %v", r)
		}
	}()

	if !succeed {
		panic("simulated failure")
	}
	return 42, nil
}
