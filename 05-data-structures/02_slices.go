// Phase 5, Exercise 2: Slices
//
// Slices are the workhorse of Go -- dynamic, flexible views into arrays.
//
// A slice has three components:
//   - Pointer to the underlying array
//   - Length  (len): number of elements
//   - Capacity (cap): max elements before reallocation
//
// Run:  go run 02_slices.go

//go:build ignore
package main

import "fmt"

func main() {
	// ── Creating slices ──
	fmt.Println("=== Creating Slices ===")

	// From a literal
	fruits := []string{"apple", "banana", "cherry"}
	fmt.Println("Literal:", fruits)

	// Using make(type, length, capacity)
	nums := make([]int, 5)    // length=5, capacity=5
	fmt.Println("make(5):", nums, "len:", len(nums), "cap:", cap(nums))

	nums2 := make([]int, 3, 10) // length=3, capacity=10
	fmt.Println("make(3,10):", nums2, "len:", len(nums2), "cap:", cap(nums2))

	// Nil slice (no underlying array)
	var nilSlice []int
	fmt.Printf("Nil slice: %v, nil? %t, len: %d\n", nilSlice, nilSlice == nil, len(nilSlice))

	// Empty slice (not nil, but empty)
	emptySlice := []int{}
	fmt.Printf("Empty slice: %v, nil? %t, len: %d\n", emptySlice, emptySlice == nil, len(emptySlice))

	// ── Slicing (creating sub-slices) ──
	fmt.Println("\n=== Slicing ===")
	numbers := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Println("Full:", numbers)
	fmt.Println("[2:5]:", numbers[2:5])   // elements 2,3,4
	fmt.Println("[:3]:", numbers[:3])     // first 3
	fmt.Println("[7:]:", numbers[7:])     // from index 7
	fmt.Println("[:]:", numbers[:])       // all (copy of slice header)

	// ── append ──
	fmt.Println("\n=== append ===")
	s := []int{1, 2, 3}
	fmt.Printf("Before: %v (len=%d, cap=%d)\n", s, len(s), cap(s))

	s = append(s, 4)
	fmt.Printf("After +4: %v (len=%d, cap=%d)\n", s, len(s), cap(s))

	s = append(s, 5, 6, 7) // append multiple
	fmt.Printf("After +5,6,7: %v (len=%d, cap=%d)\n", s, len(s), cap(s))

	// Append one slice to another
	more := []int{8, 9, 10}
	s = append(s, more...) // note the ...
	fmt.Printf("After +slice: %v (len=%d, cap=%d)\n", s, len(s), cap(s))

	// ── copy ──
	fmt.Println("\n=== copy ===")
	src := []int{1, 2, 3, 4, 5}
	dst := make([]int, 3)
	copied := copy(dst, src) // copies min(len(dst), len(src)) elements
	fmt.Printf("Copied %d elements: %v\n", copied, dst)

	// Full copy
	fullCopy := make([]int, len(src))
	copy(fullCopy, src)
	fullCopy[0] = 999
	fmt.Println("Original:", src)      // unchanged
	fmt.Println("Full copy:", fullCopy)

	// ── Slice tricks ──
	fmt.Println("\n=== Slice Tricks ===")

	// Remove element at index i
	data := []int{10, 20, 30, 40, 50}
	i := 2 // remove element at index 2 (value 30)
	data = append(data[:i], data[i+1:]...)
	fmt.Println("After remove index 2:", data)

	// Insert element at index i
	data2 := []int{10, 20, 40, 50}
	i = 2
	data2 = append(data2[:i+1], data2[i:]...)
	data2[i] = 30
	fmt.Println("After insert 30 at index 2:", data2)

	// Reverse a slice
	toReverse := []int{1, 2, 3, 4, 5}
	for left, right := 0, len(toReverse)-1; left < right; left, right = left+1, right-1 {
		toReverse[left], toReverse[right] = toReverse[right], toReverse[left]
	}
	fmt.Println("Reversed:", toReverse)

	// Filter (keep only even numbers)
	all := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	evens := []int{}
	for _, v := range all {
		if v%2 == 0 {
			evens = append(evens, v)
		}
	}
	fmt.Println("Evens from", all, ":", evens)

	// ── Capacity growth ──
	fmt.Println("\n=== Capacity Growth ===")
	var growing []int
	prevCap := 0
	for i := 0; i < 20; i++ {
		growing = append(growing, i)
		if cap(growing) != prevCap {
			fmt.Printf("  len=%2d cap=%2d (grew from %d)\n", len(growing), cap(growing), prevCap)
			prevCap = cap(growing)
		}
	}
}
