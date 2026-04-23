// Phase 5, Exercise 3: Maps
//
// Maps are Go's hash table / dictionary.
//   map[KeyType]ValueType
//
// Keys must be comparable (==, !=). Slices and maps can't be keys.
// Maps are unordered. Maps are passed by reference.
//
// Run:  go run 03_maps.go

//go:build ignore
package main

import (
	"fmt"
	"sort"
)

func main() {
	// ── Creating maps ──
	fmt.Println("=== Creating Maps ===")

	// Method 1: Literal
	ages := map[string]int{
		"Alice": 30,
		"Bob":   25,
		"Carol": 35,
	}
	fmt.Println("Ages:", ages)

	// Method 2: make
	scores := make(map[string]float64)
	scores["math"] = 95.5
	scores["science"] = 88.0
	scores["english"] = 92.3
	fmt.Println("Scores:", scores)

	// Nil map (can read but NOT write!)
	var nilMap map[string]int
	fmt.Printf("Nil map: %v, nil? %t\n", nilMap, nilMap == nil)
	// nilMap["key"] = 1  // PANIC: assignment to nil map

	// ── CRUD operations ──
	fmt.Println("\n=== CRUD Operations ===")

	// Create / Update
	ages["Dave"] = 28
	ages["Alice"] = 31 // update existing
	fmt.Println("After add/update:", ages)

	// Read
	bobAge := ages["Bob"]
	fmt.Println("Bob's age:", bobAge)

	// Check if key exists (comma ok idiom)
	age, exists := ages["Eve"]
	fmt.Printf("Eve: age=%d, exists=%t\n", age, exists)

	age, exists = ages["Alice"]
	fmt.Printf("Alice: age=%d, exists=%t\n", age, exists)

	// Delete
	delete(ages, "Bob")
	fmt.Println("After delete Bob:", ages)

	// Delete non-existent key (safe, no error)
	delete(ages, "Nobody")

	// ── Iterating ──
	fmt.Println("\n=== Iterating ===")
	for name, age := range ages {
		fmt.Printf("  %s: %d\n", name, age)
	}

	// Sorted iteration (maps are unordered)
	fmt.Println("\nSorted by key:")
	keys := make([]string, 0, len(ages))
	
	for k := range ages {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("  %s: %d\n", k, ages[k])
	}

	// ── Word frequency counter ──
	fmt.Println("\n=== Word Frequency Counter ===")
	text := "the quick brown fox jumps over the lazy dog the fox"
	freq := wordFrequency(text)
	for word, count := range freq {
		fmt.Printf("  %-8s: %d\n", word, count)
	}

	// ── Map of slices ──
	fmt.Println("\n=== Map of Slices ===")
	students := map[string][]string{
		"math":    {"Alice", "Bob", "Carol"},
		"science": {"Bob", "Dave"},
		"english": {"Alice", "Carol", "Dave", "Eve"},
	}
	for subject, names := range students {
		fmt.Printf("  %s: %v\n", subject, names)
	}

	// Add a student to a class
	students["math"] = append(students["math"], "Eve")
	fmt.Println("Math after adding Eve:", students["math"])

	// ── Nested maps ──
	fmt.Println("\n=== Nested Maps ===")
	userSettings := map[string]map[string]string{
		"alice": {
			"theme":    "dark",
			"language": "en",
		},
		"bob": {
			"theme":    "light",
			"language": "fr",
		},
	}
	fmt.Println("Alice's theme:", userSettings["alice"]["theme"])
	fmt.Println("Bob's language:", userSettings["bob"]["language"])

	// ── Maps are reference types ──
	fmt.Println("\n=== Maps Are References ===")
	original := map[string]int{"a": 1, "b": 2}
	alias := original
	alias["c"] = 3
	fmt.Println("Original:", original) // also has "c":3
	fmt.Println("Alias:", alias)

	// ── Set using map[T]bool ──
	fmt.Println("\n=== Set (map[string]bool) ===")
	set := map[string]bool{}
	items := []string{"apple", "banana", "apple", "cherry", "banana", "date"}
	for _, item := range items {
		set[item] = true
	}
	fmt.Println("Unique items:")
	for item := range set {
		fmt.Printf("  %s\n", item)
	}
	fmt.Println("Has 'apple'?", set["apple"])
	fmt.Println("Has 'grape'?", set["grape"])
}

func wordFrequency(text string) map[string]int {
	freq := make(map[string]int)
	word := ""
	for _, ch := range text {
		if ch == ' ' {
			if word != "" {
				freq[word]++
				word = ""
			}
		} else {
			word += string(ch)
		}
	}
	if word != "" {
		freq[word]++
	}
	return freq
}
