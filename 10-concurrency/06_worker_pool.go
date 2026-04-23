// Phase 10, Hands-on Challenge: Worker Pool
//
// A worker pool processes jobs concurrently with a fixed number of workers.
// Pattern: jobs channel -> N workers -> results channel
//
// Run:  go run 06_worker_pool.go

package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Job struct {
	ID      int
	Payload int
}

type Result struct {
	Job    Job
	Output int
	Worker int
}

func main() {
	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║        Worker Pool Pattern           ║")
	fmt.Println("╚══════════════════════════════════════╝")

	const numWorkers = 3
	const numJobs = 10

	jobs := make(chan Job, numJobs)
	results := make(chan Result, numJobs)

	// Start workers
	var wg sync.WaitGroup
	fmt.Printf("\nStarting %d workers...\n", numWorkers)
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			workerFunc(id, jobs, results)
		}(w)
	}

	// Send jobs
	fmt.Printf("Sending %d jobs...\n\n", numJobs)
	for j := 1; j <= numJobs; j++ {
		jobs <- Job{ID: j, Payload: rand.Intn(100)}
	}
	close(jobs) // no more jobs

	// Wait for workers to finish, then close results
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	fmt.Printf("%-8s %-10s %-10s %-10s\n", "Job", "Input", "Output", "Worker")
	fmt.Println("--------------------------------------")
	for r := range results {
		fmt.Printf("%-8d %-10d %-10d %-10d\n", r.Job.ID, r.Job.Payload, r.Output, r.Worker)
	}

	fmt.Println("\nAll jobs completed!")

	// ── Pipeline pattern ──
	fmt.Println("\n╔══════════════════════════════════════╗")
	fmt.Println("║        Pipeline Pattern              ║")
	fmt.Println("╚══════════════════════════════════════╝")

	// Stage 1: Generate numbers
	nums := generate(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)

	// Stage 2: Square them
	squared := stage("square", nums, func(n int) int { return n * n })

	// Stage 3: Add 10
	added := stage("add10", squared, func(n int) int { return n + 10 })

	// Consume results
	fmt.Println("\nPipeline results (generate -> square -> add10):")
	for v := range added {
		fmt.Printf("  %d\n", v)
	}
}

func workerFunc(id int, jobs <-chan Job, results chan<- Result) {
	for job := range jobs {
		// Simulate work
		time.Sleep(time.Duration(50+rand.Intn(100)) * time.Millisecond)
		output := job.Payload * job.Payload // square the payload
		results <- Result{Job: job, Output: output, Worker: id}
	}
}

func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out)
	}()
	return out
}

func stage(name string, in <-chan int, fn func(int) int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- fn(n)
		}
		close(out)
	}()
	_ = name
	return out
}
