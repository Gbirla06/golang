// Phase 6, Exercise 1: Structs
//
// Structs group related data together -- Go's equivalent of classes (without inheritance).
//
// Run:  go run 01_structs.go

package main

import "fmt"

// Struct definition
type Person struct {
	FirstName string
	LastName  string
	Age       int
	Email     string
}

// Nested struct
type Address struct {
	Street string
	City   string
	State  string
	Zip    string
}

type Employee struct {
	Person                // embedded struct (promoted fields)
	Title    string
	Salary   float64
	Address  Address      // named field
}

func main() {
	// ── Creating structs ──
	fmt.Println("=== Creating Structs ===")

	// Method 1: Named fields
	p1 := Person{
		FirstName: "Alice",
		LastName:  "Smith",
		Age:       30,
		Email:     "alice@example.com",
	}
	fmt.Println("Named:", p1)

	// Method 2: Positional (must match field order, fragile)
	p2 := Person{"Bob", "Jones", 25, "bob@example.com"}
	fmt.Println("Positional:", p2)

	// Method 3: Zero value
	var p3 Person
	fmt.Printf("Zero: %+v\n", p3) // %+v shows field names

	// Method 4: Partial initialization
	p4 := Person{FirstName: "Carol", Age: 35}
	fmt.Printf("Partial: %+v\n", p4)

	// ── Accessing and modifying fields ──
	fmt.Println("\n=== Access & Modify ===")
	fmt.Println("Name:", p1.FirstName, p1.LastName)
	p1.Age = 31
	fmt.Println("Updated age:", p1.Age)

	// ── Pointer to struct ──
	fmt.Println("\n=== Pointer to Struct ===")
	pp := &p1
	pp.Email = "alice.new@example.com" // auto-dereference
	fmt.Println("Updated via pointer:", p1.Email)

	// ── Comparing structs ──
	fmt.Println("\n=== Comparison ===")
	a := Person{"X", "Y", 1, "x@y"}
	b := Person{"X", "Y", 1, "x@y"}
	c := Person{"X", "Y", 2, "x@y"}
	fmt.Printf("%v == %v: %t\n", a, b, a == b)
	fmt.Printf("%v == %v: %t\n", a, c, a == c)

	// ── Embedded struct ──
	fmt.Println("\n=== Embedded Struct ===")
	emp := Employee{
		Person: Person{
			FirstName: "Dave",
			LastName:  "Wilson",
			Age:       40,
			Email:     "dave@company.com",
		},
		Title:  "Senior Engineer",
		Salary: 120000,
		Address: Address{
			Street: "123 Main St",
			City:   "Portland",
			State:  "OR",
			Zip:    "97201",
		},
	}

	// Promoted fields -- access Person fields directly
	fmt.Println("Name:", emp.FirstName, emp.LastName) // promoted
	fmt.Println("Title:", emp.Title)
	fmt.Println("City:", emp.Address.City)
	fmt.Printf("Full: %+v\n", emp)

	// ── Anonymous struct ──
	fmt.Println("\n=== Anonymous Struct ===")
	point := struct {
		X, Y int
	}{10, 20}
	fmt.Printf("Point: (%d, %d)\n", point.X, point.Y)

	// Useful for one-off data structures, like test cases
	testCases := []struct {
		input    int
		expected int
	}{
		{1, 1},
		{2, 4},
		{3, 9},
	}
	for _, tc := range testCases {
		fmt.Printf("  %d^2 = %d (expected %d)\n", tc.input, tc.input*tc.input, tc.expected)
	}
}
