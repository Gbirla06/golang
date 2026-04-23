// Phase 10, Exercise 3: Select Statement
//
// select lets you wait on multiple channel operations simultaneously.
// Like switch, but for channels. Chooses whichever is ready first.
// If multiple are ready, picks one at random.
//
// Run:  go run 03_select.go

package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	// ── Basic select ──
	fmt.Println("=== Basic Select ===")
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "from channel 1"
	}()
	go func() {
		time.Sleep(50 * time.Millisecond)
		ch2 <- "from channel 2"
	}()

	// Receive from whichever is ready first
	for i := 0; i < 2; i++ {
		select {
		case msg := <-ch1:
			fmt.Println("Received:", msg)
		case msg := <-ch2:
			fmt.Println("Received:", msg)
		}
	}

	// ── Select with timeout ──
	fmt.Println("\n=== Select with Timeout ===")
	slow := make(chan string)
	go func() {
		time.Sleep(500 * time.Millisecond)
		slow <- "slow result"
	}()

	select {
	case msg := <-slow:
		fmt.Println("Got:", msg)
	case <-time.After(200 * time.Millisecond):
		fmt.Println("Timeout! Didn't wait for slow result.")
	}

	// ── Select with default (non-blocking) ──
	fmt.Println("\n=== Non-blocking Select (default) ===")
	ch := make(chan int, 1)

	select {
	case val := <-ch:
		fmt.Println("Received:", val)
	default:
		fmt.Println("No value ready, moving on!")
	}

	ch <- 42
	select {
	case val := <-ch:
		fmt.Println("Received:", val)
	default:
		fmt.Println("No value ready")
	}

	// ── Fan-in pattern (merge multiple channels) ──
	fmt.Println("\n=== Fan-In Pattern ===")
	c1 := generator("A", 3)
	c2 := generator("B", 3)

	merged := fanIn(c1, c2)
	for i := 0; i < 6; i++ {
		fmt.Println(" ", <-merged)
	}

	// ── Ticker with select ──
	fmt.Println("\n=== Ticker ===")
	ticker := time.NewTicker(100 * time.Millisecond)
	done := make(chan bool)

	go func() {
		time.Sleep(550 * time.Millisecond)
		done <- true
	}()

	count := 0
loop:
	for {
		select {
		case t := <-ticker.C:
			count++
			fmt.Printf("  Tick %d at %s\n", count, t.Format("15:04:05.000"))
		case <-done:
			ticker.Stop()
			fmt.Println("  Ticker stopped")
			break loop
		}
	}
}

func generator(name string, count int) <-chan string {
	ch := make(chan string)
	go func() {
		for i := 1; i <= count; i++ {
			ch <- fmt.Sprintf("%s-%d", name, i)
			time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
		}
		close(ch)
	}()
	return ch
}

func fanIn(channels ...<-chan string) <-chan string {
	merged := make(chan string)
	done := make(chan struct{})

	for _, ch := range channels {
		go func(c <-chan string) {
			for val := range c {
				merged <- val
			}
			done <- struct{}{}
		}(ch)
	}

	go func() {
		for range channels {
			<-done
		}
		close(merged)
	}()

	return merged
}
