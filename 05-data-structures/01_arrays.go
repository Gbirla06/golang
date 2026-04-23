// Phase 5, Exercise 1: Arrays
//
// Arrays in Go:
//   - Fixed size (size is part of the type -- [3]int != [5]int)
//   - Passed by VALUE (copying the entire array)
//   - Rarely used directly; slices are preferred
//
// Run:  go run 01_arrays.go

//go:build ignore
package main

import "fmt"

func main() {
	// ── Declaration ──
	fmt.Println("=== Array Declaration ===")

	// Method 1: Declare with zero values
	var nums [5]int
	fmt.Println("Zero-value array:", nums) // [0 0 0 0 0]

	// Method 2: Declare and initialize
	grades := [4]float64{90.5, 85.0, 92.3, 88.7}
	fmt.Println("Grades:", grades)

	// Method 3: Let compiler count with [...]
	colors := [...]string{"red", "green", "blue"}
	fmt.Println("Colors:", colors)
	fmt.Println("Length:", len(colors))

	// Method 4: Sparse initialization (set specific indices)
	sparse := [10]int{1: 10, 5: 50, 9: 90}
	fmt.Println("Sparse:", sparse)

	// ── Accessing and modifying ──
	fmt.Println("\n=== Access & Modify ===")
	nums[0] = 10
	nums[1] = 20
	nums[2] = 30
	nums[3] = 40
	nums[4] = 50
	fmt.Println("Modified:", nums)
	fmt.Println("First:", nums[0], "Last:", nums[len(nums)-1])

	// ── Iterating ──
	fmt.Println("\n=== Iterating ===")
	// With index and value
	for i, v := range grades {
		fmt.Printf("  grades[%d] = %.1f\n", i, v)
	}

	// ── Array comparison ──
	fmt.Println("\n=== Comparison ===")
	a := [3]int{1, 2, 3}
	b := [3]int{1, 2, 3}
	c := [3]int{3, 2, 1}
	fmt.Printf("%v == %v: %t\n", a, b, a == b)
	fmt.Printf("%v == %v: %t\n", a, c, a == c)

	// ── Arrays are passed by value (copied) ──
	fmt.Println("\n=== Pass by Value ===")
	original := [3]int{1, 2, 3}
	modified := original   // copies the entire array
	modified[0] = 999
	fmt.Println("Original:", original) // unchanged!
	fmt.Println("Modified:", modified)

	// ── 2D Array (matrix) ──
	fmt.Println("\n=== 2D Array (Matrix) ===")
	matrix := [3][3]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			fmt.Printf("%3d", matrix[i][j])
		}
		fmt.Println()
	}
}
