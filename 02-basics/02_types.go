// Phase 2, Exercise 2: Data Types
//
// Go is statically typed. Once a variable has a type, it cannot change.
//
// Basic types:
//   Integers:  int, int8, int16, int32, int64
//              uint, uint8, uint16, uint32, uint64
//   Floats:    float32, float64
//   Complex:   complex64, complex128
//   Boolean:   bool
//   String:    string
//   Byte:      byte  (alias for uint8)
//   Rune:      rune  (alias for int32, represents a Unicode code point)
//
// Run:  go run 02_types.go

//go:build ignore
package main

import (
	"fmt"
	"math"
	"reflect"
	"unsafe"
)

func main() {
	// ── Integer types ──
	fmt.Println("=== Integer Types ===")
	var i int = 42             // platform-dependent: 32 or 64 bit
	var i8 int8 = 127          // -128 to 127
	var i16 int16 = 32767      // -32768 to 32767
	var i32 int32 = 2147483647 // ~2 billion
	var i64 int64 = 9223372036854775807

	fmt.Printf("int:   %d (size: %d bytes)\n", i, unsafe.Sizeof(i))
	fmt.Printf("int8:  %d (size: %d bytes, range: -128 to 127)\n", i8, unsafe.Sizeof(i8))
	fmt.Printf("int16: %d (size: %d bytes)\n", i16, unsafe.Sizeof(i16))
	fmt.Printf("int32: %d (size: %d bytes)\n", i32, unsafe.Sizeof(i32))
	fmt.Printf("int64: %d (size: %d bytes)\n", i64, unsafe.Sizeof(i64))

	// Unsigned integers (no negative values)
	var u uint = 42
	var u8 uint8 = 255 // 0 to 255
	fmt.Printf("\nuint:  %d\n", u)
	fmt.Printf("uint8: %d (range: 0 to 255)\n", u8)

	// ── Float types ──
	fmt.Println("\n=== Float Types ===")
	var f32 float32 = 3.14
	var f64 float64 = 3.141592653589793
	fmt.Printf("float32: %.2f (precision: ~7 digits)\n", f32)
	fmt.Printf("float64: %.15f (precision: ~15 digits)\n", f64)
	fmt.Printf("Max float64: %e\n", math.MaxFloat64)
	fmt.Printf("Smallest positive float64: %e\n", math.SmallestNonzeroFloat64)

	// ── Boolean ──
	fmt.Println("\n=== Boolean ===")
	isGoFun := true
	isHard := false
	fmt.Printf("Go is fun: %t, Go is hard: %t\n", isGoFun, isHard)
	fmt.Printf("NOT isHard: %t\n", !isHard)
	fmt.Printf("isGoFun AND NOT isHard: %t\n", isGoFun && !isHard)

	// ── String ──
	fmt.Println("\n=== String ===")
	greeting := "Hello, Go!"
	multiline := `This is a raw string literal.
It can span multiple lines.
Special chars like \n are NOT interpreted.`

	fmt.Println(greeting)
	fmt.Println(multiline)
	fmt.Printf("Length of greeting: %d bytes\n", len(greeting))

	// ── Byte and Rune ──
	fmt.Println("\n=== Byte and Rune ===")
	var b byte = 'A' // byte is uint8 -- stores ASCII value
	var r rune = '世' // rune is int32 -- stores Unicode code point
	fmt.Printf("byte 'A': value=%d, char=%c\n", b, b)
	fmt.Printf("rune '世': value=%d (U+%04X), char=%c\n", r, r, r)

	// ── Type checking with reflect ──
	fmt.Println("\n=== Type Checking ===")
	fmt.Println("Type of 42:", reflect.TypeOf(42))
	fmt.Println("Type of 3.14:", reflect.TypeOf(3.14))
	fmt.Println("Type of true:", reflect.TypeOf(true))
	fmt.Println("Type of \"hi\":", reflect.TypeOf("hi"))

	// ── Number literals in different bases ──
	fmt.Println("\n=== Number Literals ===")
	decimal := 42
	binary := 0b101010          // binary (Go 1.13+)
	octal := 0o52               // octal
	hex := 0x2A                 // hexadecimal
	withUnderscore := 1_000_000 // underscores for readability
	fmt.Printf("decimal: %d\n", decimal)
	fmt.Printf("binary 0b101010: %d\n", binary)
	fmt.Printf("octal 0o52: %d\n", octal)
	fmt.Printf("hex 0x2A: %d\n", hex)
	fmt.Printf("1_000_000: %d\n", withUnderscore)
}
