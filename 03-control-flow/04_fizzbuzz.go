// Phase 3, Hands-on Challenge 1: FizzBuzz
//
// Classic programming challenge:
//   - Print numbers 1 to 50
//   - For multiples of 3, print "Fizz" instead
//   - For multiples of 5, print "Buzz" instead
//   - For multiples of both 3 and 5, print "FizzBuzz"
//
// Run:  go run 04_fizzbuzz.go

//go:build ignore
package main

import "fmt"

func main() {
	fmt.Println("╔═══════════════════╗")
	fmt.Println("║     FizzBuzz      ║")
	fmt.Println("╚═══════════════════╝")
	fmt.Println()

	for i := 1; i <= 50; i++ {
		switch {
		case i%15 == 0:
			fmt.Printf("%3d: FizzBuzz\n", i)
		case i%3 == 0:
			fmt.Printf("%3d: Fizz\n", i)
		case i%5 == 0:
			fmt.Printf("%3d: Buzz\n", i)
		default:
			fmt.Printf("%3d: %d\n", i, i)
		}
	}
}
