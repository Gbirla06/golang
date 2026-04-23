// Phase 11, Exercise 5: CLI Flags and Arguments
//
// Go provides two ways to handle CLI arguments:
//   os.Args:       raw command-line arguments
//   flag package:  structured flag parsing
//
// Try running with different flags:
//   go run 05_cli_flags.go
//   go run 05_cli_flags.go -name Alice -count 5 -verbose
//   go run 05_cli_flags.go -h
//
// Run:  go run 05_cli_flags.go -name World -count 3 -upper

package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	// ── os.Args (raw arguments) ──
	fmt.Println("=== os.Args ===")
	fmt.Println("Number of args:", len(os.Args))
	for i, arg := range os.Args {
		fmt.Printf("  [%d] %s\n", i, arg)
	}

	// ── flag package ──
	fmt.Println("\n=== Flag Package ===")

	name := flag.String("name", "Go Learner", "your name")
	count := flag.Int("count", 1, "number of greetings")
	upper := flag.Bool("upper", false, "uppercase output")
	verbose := flag.Bool("verbose", false, "enable verbose mode")

	flag.Parse()

	// Remaining (non-flag) arguments
	remaining := flag.Args()

	if *verbose {
		fmt.Println("Verbose mode enabled")
		fmt.Printf("Flags: name=%q count=%d upper=%t\n", *name, *count, *upper)
		if len(remaining) > 0 {
			fmt.Println("Extra args:", remaining)
		}
	}

	fmt.Println("\n--- Output ---")
	for i := 0; i < *count; i++ {
		greeting := fmt.Sprintf("Hello, %s! (#%d)", *name, i+1)
		if *upper {
			greeting = strings.ToUpper(greeting)
		}
		fmt.Println(greeting)
	}

	// ── Environment Variables ──
	fmt.Println("\n=== Environment Variables ===")
	home := os.Getenv("HOME")
	user := os.Getenv("USER")
	shell := os.Getenv("SHELL")

	fmt.Printf("HOME:  %s\n", home)
	fmt.Printf("USER:  %s\n", user)
	fmt.Printf("SHELL: %s\n", shell)

	// Set and read a custom env var
	os.Setenv("MY_APP_ENV", "development")
	fmt.Printf("MY_APP_ENV: %s\n", os.Getenv("MY_APP_ENV"))

	// Get with default
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}
	fmt.Printf("DB_HOST: %s (from env or default)\n", dbHost)
}
