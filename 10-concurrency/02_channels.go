// Phase 10, Exercise 2: Channels
//
// Channels are the primary way goroutines communicate.
// "Don't communicate by sharing memory; share memory by communicating."
//
// Types:
//   Unbuffered: ch := make(chan T)       -- sender blocks until receiver is ready
//   Buffered:   ch := make(chan T, size) -- sender blocks only when buffer is full
//
// Directional channels:
//   chan<- T   send-only
//   <-chan T   receive-only
//
// Run:  go run 02_channels.go

package main

import (
	"fmt"
	"time"
)

func main() {
	// ── Unbuffered channel ──
	fmt.Println("=== Unbuffered Channel ===")
	ch := make(chan string)

	go func() {
		ch <- "Hello from goroutine!" // send
	}()

	msg := <-ch // receive (blocks until message arrives)
	fmt.Println(msg)

	// ── Sending multiple values ──
	fmt.Println("\n=== Multiple Values ===")
	nums := make(chan int)

	go func() {
		for i := 1; i <= 5; i++ {
			nums <- i
		}
		close(nums) // IMPORTANT: close when done sending
	}()

	// Range over channel (loops until channel is closed)
	for n := range nums {
		fmt.Printf("Received: %d\n", n)
	}

	// ── Buffered channel ──
	fmt.Println("\n=== Buffered Channel ===")
	buffered := make(chan int, 3) // can hold 3 values without blocking

	buffered <- 1
	buffered <- 2
	buffered <- 3
	// buffered <- 4  // would block! buffer is full

	fmt.Println(<-buffered) // 1
	fmt.Println(<-buffered) // 2
	fmt.Println(<-buffered) // 3
	fmt.Printf("Length: %d, Capacity: %d\n", len(buffered), cap(buffered))

	// ── Channel as function parameter (directional) ──
	fmt.Println("\n=== Directional Channels ===")
	jobs := make(chan int, 5)
	results := make(chan int, 5)

	// Producer
	go producer(jobs)

	// Worker (3 concurrent workers)
	for w := 0; w < 3; w++ {
		go worker(w, jobs, results)
	}

	// Collect results
	for i := 0; i < 5; i++ {
		fmt.Printf("  Result: %d\n", <-results)
	}

	// ── Check if channel is closed ──
	fmt.Println("\n=== Checking Channel Close ===")
	ch2 := make(chan int, 2)
	ch2 <- 42
	close(ch2)

	val, ok := <-ch2
	fmt.Printf("Value: %d, Open: %t\n", val, ok) // 42, true

	val, ok = <-ch2
	fmt.Printf("Value: %d, Open: %t\n", val, ok) // 0, false (closed, zero value)

	// ── Channel for signaling (done channel) ──
	fmt.Println("\n=== Done Channel (signaling) ===")
	done := make(chan struct{}) // empty struct uses zero memory

	go func() {
		fmt.Println("  Working...")
		time.Sleep(100 * time.Millisecond)
		fmt.Println("  Done!")
		close(done) // signal completion
	}()

	<-done // wait for signal
	fmt.Println("Main: worker finished")
}

func producer(jobs chan<- int) { // send-only channel
	for i := 1; i <= 5; i++ {
		jobs <- i
	}
	close(jobs)
}

func worker(id int, jobs <-chan int, results chan<- int) { // receive-only, send-only
	for j := range jobs {
		time.Sleep(50 * time.Millisecond)
		results <- j * j
	}
}
