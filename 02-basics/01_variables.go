// Phase 2, Exercise 1: Variables and Declarations
//
// Go has multiple ways to declare variables:
//   1. var name type = value   (full declaration)
//   2. var name type           (zero value)
//   3. var name = value        (type inferred)
//   4. name := value           (short declaration -- most common, only inside functions)
//
// Run:  go run 01_variables.go

//go:build ignore

package main

import "fmt"

func main() {
	fmt.Println("=== Variable Declarations ===")

	// Method 1: Full declaration with type and value
	var firstName string = "John"
	var age int = 30

	// Method 2: Declare with type only -- gets "zero value"
	// Zero values: int=0, float64=0.0, string="", bool=false
	var middleName string
	var score int
	var isActive bool
	var salary float64

	fmt.Println("First name:", firstName)
	fmt.Println("Age:", age)
	fmt.Printf("Zero values -> string:%q int:%d bool:%t float64:%f\n",
		middleName, score, isActive, salary)

	// Method 3: Type inference (Go figures out the type from the value)
	var lastName = "Doe"
	var height = 5.9
	var isStudent = true
	fmt.Printf("\nInferred types -> lastName:%T height:%T isStudent:%T\n",
		lastName, height, isStudent)

	// Method 4: Short declaration with := (most common, only inside functions)
	city := "New York"
	zipCode := 10001
	temperature := 72.5
	fmt.Printf("Short decl -> city:%s zip:%d temp:%.1f\n", city, zipCode, temperature)

	// Multiple variable declaration
	var (
		country  string  = "USA"
		currency string  = "USD"
		gdp      float64 = 21.43
	)
	fmt.Printf("\nBlock decl -> %s uses %s, GDP: %.2f trillion\n", country, currency, gdp)

	// Multiple short declarations on one line
	x, y, z := 1, 2, 3
	fmt.Printf("Multiple short -> x:%d y:%d z:%d\n", x, y, z)

	// Swapping variables (Go makes it easy)
	a, b := 10, 20
	fmt.Printf("\nBefore swap: a=%d, b=%d\n", a, b)
	a, b = b, a
	fmt.Printf("After swap:  a=%d, b=%d\n", a, b)

	// Reassignment vs redeclaration
	count := 5
	count = 10 // reassignment (=)  -- variable already exists
	fmt.Println("\nReassigned count:", count)

	// Unused variables cause a compile error in Go!
	// Uncomment the next line to see the error:
	// unused := "this will cause an error"
}
