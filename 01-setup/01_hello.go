// Phase 1, Exercise 1: Hello World
//
// This is the simplest Go program. Every Go file starts with a package declaration.
// The "main" package is special -- it defines an executable program.
// The main() function is the entry point of the program.
//
// Run:  go run 01_hello.go

//go:build ignore
package main

import "fmt"

func main() {
	// fmt.Println prints a line to standard output, adding a newline at the end
	fmt.Println("Hello, World!")
	fmt.Println("Welcome to Go programming!")
}