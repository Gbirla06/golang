// Phase 14, Exercise 3: Embed, Build Tags, and Unsafe
//
// - embed: Embed files directly in the binary
// - Build tags: Conditional compilation
// - unsafe: Low-level memory access (use with extreme caution)
//
// Run:  go run 03_embed_and_generate.go

package main

import (
	_ "embed"
	"fmt"
	"unsafe"
)

//go:embed version.txt
var versionInfo string

func main() {
	// ── Embed files in binary ──
	fmt.Println("=== Embedded Files ===")
	fmt.Println("Version info:", versionInfo)

	// ── unsafe package ──
	fmt.Println("\n=== unsafe Package (use sparingly!) ===")

	// Sizeof -- how many bytes a type uses
	var i int64 = 42
	var f float64 = 3.14
	var b bool = true
	var s string = "Go"

	fmt.Printf("sizeof(int64):   %d bytes\n", unsafe.Sizeof(i))
	fmt.Printf("sizeof(float64): %d bytes\n", unsafe.Sizeof(f))
	fmt.Printf("sizeof(bool):    %d bytes\n", unsafe.Sizeof(b))
	fmt.Printf("sizeof(string):  %d bytes (header only: ptr + len)\n", unsafe.Sizeof(s))

	// Struct alignment and padding
	type PoorlyAligned struct {
		A bool    // 1 byte + 7 padding
		B float64 // 8 bytes
		C bool    // 1 byte + 7 padding
		D float64 // 8 bytes
	}

	type WellAligned struct {
		B float64 // 8 bytes
		D float64 // 8 bytes
		A bool    // 1 byte
		C bool    // 1 byte + 6 padding
	}

	fmt.Printf("\nPoorly aligned struct: %d bytes\n", unsafe.Sizeof(PoorlyAligned{}))
	fmt.Printf("Well aligned struct:   %d bytes\n", unsafe.Sizeof(WellAligned{}))
	fmt.Println("(Order fields from largest to smallest to minimize padding)")

	// Offsetof -- byte offset of a struct field
	type Point struct {
		X int32
		Y int32
		Z int32
	}
	fmt.Printf("\nPoint field offsets: X=%d, Y=%d, Z=%d\n",
		unsafe.Offsetof(Point{}.X),
		unsafe.Offsetof(Point{}.Y),
		unsafe.Offsetof(Point{}.Z))

	// ── Build tags info ──
	fmt.Println("\n=== Build Tags (compile-time conditions) ===")
	fmt.Println("Build tags control which files are included in compilation:")
	fmt.Println("  //go:build linux     -- only compile on Linux")
	fmt.Println("  //go:build !windows  -- compile everywhere except Windows")
	fmt.Println("  //go:build debug     -- only with: go build -tags debug")
	fmt.Println("  //go:build integration  -- for integration tests")
	fmt.Println()
	fmt.Println("Usage: go build -tags \"debug,integration\" .")
}
