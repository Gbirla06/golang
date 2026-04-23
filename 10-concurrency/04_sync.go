// Phase 10, Exercise 4: sync Package -- Mutex, RWMutex, Once
//
// When goroutines access shared data, you need synchronization.
//   Mutex:    mutual exclusion lock (one goroutine at a time)
//   RWMutex:  multiple readers OR one writer
//   Once:     execute a function exactly once
//
// Run:  go run 04_sync.go

package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// ── Safe counter with Mutex ──
type SafeCounter struct {
	mu sync.Mutex
	v  map[string]int
}

func (c *SafeCounter) Inc(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.v[key]++
}

func (c *SafeCounter) Get(key string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.v[key]
}

// ── Cache with RWMutex ──
type Cache struct {
	mu    sync.RWMutex
	items map[string]string
}

func NewCache() *Cache {
	return &Cache{items: make(map[string]string)}
}

func (c *Cache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = value
}

func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock() // read lock -- multiple readers allowed
	defer c.mu.RUnlock()
	val, ok := c.items[key]
	return val, ok
}

func main() {
	// ── Mutex: safe concurrent access ──
	fmt.Println("=== Mutex ===")
	counter := SafeCounter{v: make(map[string]int)}
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Inc("key")
		}()
	}
	wg.Wait()
	fmt.Println("Counter value (expect 1000):", counter.Get("key"))

	// ── Without mutex (RACE CONDITION!) ──
	fmt.Println("\n=== Unsafe Counter (race condition) ===")
	unsafeCount := 0
	var wg2 sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			unsafeCount++ // DATA RACE: multiple goroutines read/write
		}()
	}
	wg2.Wait()
	fmt.Printf("Unsafe count (should be 1000, got %d) -- race!\n", unsafeCount)

	// ── Atomic operations (lock-free) ──
	fmt.Println("\n=== Atomic Operations ===")
	var atomicCount int64
	var wg3 sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg3.Add(1)
		go func() {
			defer wg3.Done()
			atomic.AddInt64(&atomicCount, 1) // atomic increment
		}()
	}
	wg3.Wait()
	fmt.Println("Atomic count (expect 1000):", atomic.LoadInt64(&atomicCount))

	// ── RWMutex ──
	fmt.Println("\n=== RWMutex Cache ===")
	cache := NewCache()
	var wg4 sync.WaitGroup

	// Writers
	for i := 0; i < 5; i++ {
		wg4.Add(1)
		go func(id int) {
			defer wg4.Done()
			key := fmt.Sprintf("key%d", id)
			cache.Set(key, fmt.Sprintf("value%d", id))
		}(i)
	}

	wg4.Wait()

	// Readers (can run concurrently)
	for i := 0; i < 5; i++ {
		wg4.Add(1)
		go func(id int) {
			defer wg4.Done()
			key := fmt.Sprintf("key%d", id)
			if val, ok := cache.Get(key); ok {
				fmt.Printf("  %s = %s\n", key, val)
			}
		}(i)
	}
	wg4.Wait()

	// ── sync.Once ──
	fmt.Println("\n=== sync.Once ===")
	var once sync.Once
	var wg5 sync.WaitGroup

	initFunc := func() {
		fmt.Println("  Initialization (runs only once!)")
	}

	for i := 0; i < 5; i++ {
		wg5.Add(1)
		go func(id int) {
			defer wg5.Done()
			fmt.Printf("  Goroutine %d calling once.Do\n", id)
			once.Do(initFunc) // only first call executes initFunc
		}(i)
	}
	wg5.Wait()
}
