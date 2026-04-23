// Phase 10, Exercise 5: Context Package
//
// context.Context carries deadlines, cancellation signals, and values
// across goroutine boundaries. Essential for production Go code.
//
// Key functions:
//   context.Background()           -- root context (starting point)
//   context.WithCancel(parent)     -- manual cancellation
//   context.WithTimeout(parent, d) -- auto-cancel after duration
//   context.WithDeadline(parent, t)-- auto-cancel at specific time
//   context.WithValue(parent, k,v) -- attach values (use sparingly)
//
// Run:  go run 05_context.go

package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// ── WithCancel ──
	fmt.Println("=== context.WithCancel ===")
	ctx, cancel := context.WithCancel(context.Background())

	go worker(ctx, "Worker-1")

	time.Sleep(300 * time.Millisecond)
	fmt.Println("Main: cancelling worker...")
	cancel() // signal the worker to stop
	time.Sleep(100 * time.Millisecond)

	// ── WithTimeout ──
	fmt.Println("\n=== context.WithTimeout ===")
	ctx2, cancel2 := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel2()

	result := make(chan string, 1)
	go func() {
		time.Sleep(500 * time.Millisecond) // simulated slow operation
		result <- "operation completed"
	}()

	select {
	case res := <-result:
		fmt.Println("Got result:", res)
	case <-ctx2.Done():
		fmt.Println("Timeout:", ctx2.Err())
	}

	// ── WithTimeout (succeeds) ──
	fmt.Println("\n=== Timeout (fast enough) ===")
	ctx3, cancel3 := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel3()

	result2 := make(chan string, 1)
	go func() {
		time.Sleep(100 * time.Millisecond)
		result2 <- "fast result"
	}()

	select {
	case res := <-result2:
		fmt.Println("Got result:", res)
	case <-ctx3.Done():
		fmt.Println("Timeout:", ctx3.Err())
	}

	// ── WithValue ──
	fmt.Println("\n=== context.WithValue ===")
	ctx4 := context.WithValue(context.Background(), "userID", "user-42")
	ctx4 = context.WithValue(ctx4, "requestID", "req-abc123")

	processRequest(ctx4)

	// ── Cascading cancellation ──
	fmt.Println("\n=== Cascading Cancellation ===")
	parentCtx, parentCancel := context.WithCancel(context.Background())

	// Child contexts automatically cancelled when parent is
	child1Ctx, _ := context.WithCancel(parentCtx)
	child2Ctx, _ := context.WithCancel(parentCtx)

	go worker(child1Ctx, "Child-1")
	go worker(child2Ctx, "Child-2")

	time.Sleep(200 * time.Millisecond)
	fmt.Println("Main: cancelling parent (cancels all children)...")
	parentCancel()
	time.Sleep(100 * time.Millisecond)
}

func worker(ctx context.Context, name string) {
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("  %s: stopped (%v)\n", name, ctx.Err())
			return
		default:
			fmt.Printf("  %s: working...\n", name)
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func processRequest(ctx context.Context) {
	userID := ctx.Value("userID")
	reqID := ctx.Value("requestID")
	fmt.Printf("  Processing request %v for user %v\n", reqID, userID)
}
