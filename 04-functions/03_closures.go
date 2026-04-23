// Phase 4, Exercise 3: Anonymous Functions and Closures
//
// - Anonymous functions: functions without a name
// - Closures: functions that capture variables from their enclosing scope
// - Functions are first-class: can be assigned to variables, passed as args, returned
//
// Run:  go run 03_closures.go

//go:build ignore
package main

import "fmt"

func main() {
	// ── Anonymous function (immediately invoked) ──
	fmt.Println("=== Anonymous Function (IIFE) ===")
	func() {
		fmt.Println("I'm an anonymous function!")
	}()

	// Anonymous function with arguments
	func(name string) {
		fmt.Printf("Hello, %s from anonymous func!\n", name)
	}("Gopher")

	// ── Function as a variable ──
	fmt.Println("\n=== Function as Variable ===")
	multiply := func(a, b int) int {
		return a * b
	}
	fmt.Println("3 * 4 =", multiply(3, 4))
	fmt.Printf("Type of multiply: %T\n", multiply)

	// ── Closure: capturing outer variables ──
	fmt.Println("\n=== Closures ===")
	message := "Hello"
	printer := func() {
		fmt.Println(message) // captures 'message' from outer scope
	}
	printer()
	message = "World" // changing outer variable affects the closure
	printer()         // prints "World" -- closures capture by reference!

	// ── Counter using closure (stateful function) ──
	fmt.Println("\n=== Counter Closure ===")
	counter := makeCounter()
	fmt.Println(counter()) // 1
	fmt.Println(counter()) // 2
	fmt.Println(counter()) // 3

	counter2 := makeCounter() // independent counter
	fmt.Println(counter2())   // 1 (separate state)
	fmt.Println(counter())    // 4 (original continues)

	// ── Function as parameter (higher-order function) ──
	fmt.Println("\n=== Function as Parameter ===")
	apply(10, 5, func(a, b int) int { return a + b }, "add")
	apply(10, 5, func(a, b int) int { return a - b }, "sub")
	apply(10, 5, func(a, b int) int { return a * b }, "mul")

	// ── Map/Transform using function parameter ──
	fmt.Println("\n=== Transform with Function Parameter ===")
	numbers := []int{1, 2, 3, 4, 5}

	doubled := transform(numbers, func(n int) int { return n * 2 })
	fmt.Println("Doubled:", doubled)

	squared := transform(numbers, func(n int) int { return n * n })
	fmt.Println("Squared:", squared)

	// ── Function returning a function ──
	fmt.Println("\n=== Function Returning Function ===")
	addFive := makeAdder(5)
	addTen := makeAdder(10)
	fmt.Println("addFive(3):", addFive(3))
	fmt.Println("addTen(3):", addTen(3))

	// ── Closure for memoization ──
	fmt.Println("\n=== Memoized Fibonacci ===")
	fib := memoFib()
	for i := 0; i <= 10; i++ {
		fmt.Printf("fib(%d) = %d\n", i, fib(i))
	}
}

// Returns a closure that increments and returns a count
func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// Higher-order function: takes a function as parameter
func apply(a, b int, op func(int, int) int, name string) {
	result := op(a, b)
	fmt.Printf("%s(%d, %d) = %d\n", name, a, b, result)
}

// Transform a slice using a function
func transform(nums []int, fn func(int) int) []int {
	result := make([]int, len(nums))
	for i, n := range nums {
		result[i] = fn(n)
	}
	return result
}

// Returns a function that adds n to its argument
func makeAdder(n int) func(int) int {
	return func(x int) int {
		return x + n
	}
}

// Memoized Fibonacci using closure
func memoFib() func(int) int {
	cache := map[int]int{}
	var fib func(int) int
	fib = func(n int) int {
		if n <= 1 {
			return n
		}
		if val, ok := cache[n]; ok {
			return val
		}
		cache[n] = fib(n-1) + fib(n-2)
		return cache[n]
	}
	return fib
}
