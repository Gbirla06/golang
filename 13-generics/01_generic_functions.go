// Phase 13, Exercise 1: Generic Functions
//
// Generics (Go 1.18+) let you write functions and types that work
// with multiple types while maintaining type safety.
//
// Syntax: func Name[T constraint](params) returnType
//
// Built-in constraints:
//   any         -- any type (alias for interface{})
//   comparable  -- types that support == and !=
//
// Run:  go run 01_generic_functions.go

package main

import (
	"cmp"
	"fmt"
)

// ── Generic function: works with any ordered type ──
func Min[T cmp.Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// ── Generic contains (works with any comparable type) ──
func Contains[T comparable](slice []T, target T) bool {
	for _, v := range slice {
		if v == target {
			return true
		}
	}
	return false
}

// ── Generic filter ──
func Filter[T any](slice []T, predicate func(T) bool) []T {
	result := make([]T, 0)
	for _, v := range slice {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

// ── Generic map (transform) ──
func Map[T any, U any](slice []T, transform func(T) U) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = transform(v)
	}
	return result
}

// ── Generic reduce (fold) ──
func Reduce[T any, U any](slice []T, initial U, fn func(U, T) U) U {
	acc := initial
	for _, v := range slice {
		acc = fn(acc, v)
	}
	return acc
}

// ── Generic sum for numeric types ──
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~float32 | ~float64
}

func Sum[T Number](nums []T) T {
	var total T
	for _, n := range nums {
		total += n
	}
	return total
}

// ── Generic index ──
func IndexOf[T comparable](slice []T, target T) int {
	for i, v := range slice {
		if v == target {
			return i
		}
	}
	return -1
}

// ── Generic unique ──
func Unique[T comparable](slice []T) []T {
	seen := make(map[T]bool)
	result := make([]T, 0)
	for _, v := range slice {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}

func main() {
	fmt.Println("=== Generic Min/Max ===")
	fmt.Println("Min(3, 7):", Min(3, 7))
	fmt.Println("Min(3.14, 2.72):", Min(3.14, 2.72))
	fmt.Println("Min(\"apple\", \"banana\"):", Min("apple", "banana"))
	fmt.Println("Max(100, 42):", Max(100, 42))

	fmt.Println("\n=== Generic Contains ===")
	ints := []int{1, 2, 3, 4, 5}
	fmt.Println("Contains(ints, 3):", Contains(ints, 3))
	fmt.Println("Contains(ints, 9):", Contains(ints, 9))

	words := []string{"go", "rust", "python"}
	fmt.Println("Contains(words, \"go\"):", Contains(words, "go"))

	fmt.Println("\n=== Generic Filter ===")
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	evens := Filter(nums, func(n int) bool { return n%2 == 0 })
	fmt.Println("Evens:", evens)

	longWords := Filter([]string{"go", "python", "rust", "javascript"}, func(s string) bool {
		return len(s) > 3
	})
	fmt.Println("Long words:", longWords)

	fmt.Println("\n=== Generic Map ===")
	doubled := Map(nums, func(n int) int { return n * 2 })
	fmt.Println("Doubled:", doubled)

	lengths := Map([]string{"go", "python", "rust"}, func(s string) int {
		return len(s)
	})
	fmt.Println("Lengths:", lengths)

	asStrings := Map(ints, func(n int) string {
		return fmt.Sprintf("#%d", n)
	})
	fmt.Println("As strings:", asStrings)

	fmt.Println("\n=== Generic Reduce ===")
	sum := Reduce(nums, 0, func(acc, n int) int { return acc + n })
	fmt.Println("Sum:", sum)

	product := Reduce([]int{1, 2, 3, 4, 5}, 1, func(acc, n int) int { return acc * n })
	fmt.Println("Product:", product)

	concat := Reduce([]string{"Go", " ", "is", " ", "great"}, "", func(acc, s string) string {
		return acc + s
	})
	fmt.Println("Concat:", concat)

	fmt.Println("\n=== Generic Sum ===")
	fmt.Println("Sum ints:", Sum([]int{1, 2, 3, 4, 5}))
	fmt.Println("Sum floats:", Sum([]float64{1.1, 2.2, 3.3}))

	fmt.Println("\n=== Generic IndexOf ===")
	fmt.Println("IndexOf 3:", IndexOf(ints, 3))
	fmt.Println("IndexOf 99:", IndexOf(ints, 99))

	fmt.Println("\n=== Generic Unique ===")
	dupes := []int{1, 2, 3, 2, 4, 3, 5, 1}
	fmt.Println("Unique:", Unique(dupes))
	fmt.Println("Unique strings:", Unique([]string{"a", "b", "a", "c", "b"}))
}
