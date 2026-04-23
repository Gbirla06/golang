// Phase 10, Exercise 1: Goroutines
//
// A goroutine is a lightweight thread managed by the Go runtime.
// Launch with: go functionName(args)
//
// Goroutines run concurrently -- the scheduler decides when each runs.
// Use sync.WaitGroup to wait for goroutines to finish.
//
// Run:  go run 01_goroutines.go

package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// ── Basic goroutine ──
	fmt.Println("=== Basic Goroutine ===")
	go sayHello("Goroutine") // launches in background
	fmt.Println("Main function continues immediately")
	time.Sleep(100 * time.Millisecond) // crude wait -- don't do this in real code

	// ── WaitGroup (proper way to wait) ──
	fmt.Println("\n=== WaitGroup ===")
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1) // increment counter before launching
		go func(id int) {
			defer wg.Done() // decrement when done
			fmt.Printf("  Worker %d starting\n", id)
			time.Sleep(time.Duration(id) * 50 * time.Millisecond)
			fmt.Printf("  Worker %d done\n", id)
		}(i) // pass i by value to avoid closure bug
	}

	wg.Wait() // blocks until counter reaches 0
	fmt.Println("All workers finished!")

	// ── Concurrent vs Sequential ──
	fmt.Println("\n=== Sequential vs Concurrent ===")

	start := time.Now()
	for i := 0; i < 5; i++ {
		doWork(i)
	}
	fmt.Printf("Sequential: %v\n", time.Since(start))

	start = time.Now()
	var wg2 sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg2.Add(1)
		go func(id int) {
			defer wg2.Done()
			doWork(id)
		}(i)
	}
	wg2.Wait()
	fmt.Printf("Concurrent: %v\n", time.Since(start))

	// ── Anonymous goroutine ──
	fmt.Println("\n=== Anonymous Goroutine ===")
	var wg3 sync.WaitGroup
	wg3.Add(1)
	go func() {
		defer wg3.Done()
		fmt.Println("  I'm an anonymous goroutine!")
	}()
	wg3.Wait()

	// ── Common bug: closure over loop variable ──
	fmt.Println("\n=== Closure Bug Demo ===")
	var wg4 sync.WaitGroup

	// WRONG way (all goroutines may see the same value of i):
	fmt.Println("Wrong (may print same value):")
	for i := 0; i < 3; i++ {
		wg4.Add(1)
		go func() {
			defer wg4.Done()
			fmt.Printf("  i = %d\n", i) // captures variable, not value
		}()
	}
	wg4.Wait()

	// RIGHT way (pass as parameter):
	fmt.Println("Right (each gets its own copy):")
	for i := 0; i < 3; i++ {
		wg4.Add(1)
		go func(n int) {
			defer wg4.Done()
			fmt.Printf("  n = %d\n", n)
		}(i)
	}
	wg4.Wait()
}

func sayHello(from string) {
	fmt.Printf("  Hello from %s!\n", from)
}

func doWork(id int) {
	time.Sleep(100 * time.Millisecond)
}
