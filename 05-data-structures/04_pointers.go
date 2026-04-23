// Phase 5, Exercise 4: Pointers
//
// A pointer holds the memory address of a value.
//   &x  = "address of x"
//   *p  = "value at address p" (dereferencing)
//
// Go has pointers but NO pointer arithmetic (unlike C).
// Pointers enable pass-by-reference behavior.
//
// Run:  go run 04_pointers.go

//go:build ignore
package main

import "fmt"

func main() {
	// ── Basics ──
	fmt.Println("=== Pointer Basics ===")
	x := 42
	p := &x // p is a pointer to x

	fmt.Printf("x  = %d\n", x)
	fmt.Printf("&x = %p (address of x)\n", &x)
	fmt.Printf("p  = %p (pointer value = address)\n", p)
	fmt.Printf("*p = %d (dereferenced = value at address)\n", *p)
	fmt.Printf("Type of p: %T\n", p)

	// Modify through pointer
	*p = 100
	fmt.Printf("\nAfter *p = 100:\n")
	fmt.Printf("x = %d (changed via pointer!)\n", x)

	// ── Zero value of pointer is nil ──
	fmt.Println("\n=== Nil Pointer ===")
	var ptr *int
	fmt.Printf("Nil pointer: %v\n", ptr)
	fmt.Printf("Is nil? %t\n", ptr == nil)
	// *ptr would panic: "nil pointer dereference"

	// ── new() function ──
	fmt.Println("\n=== new() Function ===")
	np := new(int) // allocates, returns *int pointing to zero value
	fmt.Printf("new(int): value=%d, address=%p\n", *np, np)
	*np = 42
	fmt.Printf("After assignment: value=%d\n", *np)

	// ── Pass by value vs pass by pointer ──
	fmt.Println("\n=== Pass by Value vs Pointer ===")
	a := 10
	fmt.Println("Before doubleValue:", a)
	doubleValue(a)
	fmt.Println("After doubleValue:", a) // unchanged!

	fmt.Println("\nBefore doublePointer:", a)
	doublePointer(&a)
	fmt.Println("After doublePointer:", a) // changed!

	// ── Pointer to struct ──
	fmt.Println("\n=== Pointer to Struct ===")
	type Point struct {
		X, Y int
	}

	pt := Point{10, 20}
	pp := &pt
	fmt.Printf("Point: %v\n", pt)

	// Go automatically dereferences struct pointers
	pp.X = 100 // same as (*pp).X = 100
	fmt.Printf("After pp.X = 100: %v\n", pt)

	// ── Function returning pointer ──
	fmt.Println("\n=== Returning Pointer from Function ===")
	name := createString("Hello, Pointer!")
	fmt.Println("Returned:", *name)

	// ── Pointer to pointer ──
	fmt.Println("\n=== Pointer to Pointer ===")
	val := 42
	p1 := &val
	p2 := &p1 // pointer to pointer

	fmt.Printf("val  = %d\n", val)
	fmt.Printf("*p1  = %d\n", *p1)
	fmt.Printf("**p2 = %d\n", **p2)

	**p2 = 999
	fmt.Printf("After **p2 = 999: val = %d\n", val)

	// ── Swap using pointers ──
	fmt.Println("\n=== Swap with Pointers ===")
	m, n := 10, 20
	fmt.Printf("Before: m=%d, n=%d\n", m, n)
	swap(&m, &n)
	fmt.Printf("After:  m=%d, n=%d\n", m, n)

	// ── Slices and maps are already reference types ──
	fmt.Println("\n=== Reference Types (no pointer needed) ===")
	slice := []int{1, 2, 3}
	modifySlice(slice)
	fmt.Println("Slice after function:", slice) // modified!

	mp := map[string]int{"a": 1}
	modifyMap(mp)
	fmt.Println("Map after function:", mp) // modified!
}

func doubleValue(n int) {
	n *= 2 // modifies local copy only
}

func doublePointer(n *int) {
	*n *= 2 // modifies the original
}

func createString(s string) *string {
	result := s + " (created in function)"
	return &result // safe in Go -- compiler moves to heap
}

func swap(a, b *int) {
	*a, *b = *b, *a
}

func modifySlice(s []int) {
	s[0] = 999
}

func modifyMap(m map[string]int) {
	m["b"] = 2
}
