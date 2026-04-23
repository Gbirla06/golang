// Phase 7, Exercise 1: Interfaces
//
// An interface defines a set of method signatures.
// Any type that implements ALL the methods satisfies the interface -- implicitly.
// No "implements" keyword needed!
//
// This is Go's way of achieving polymorphism.
//
// Run:  go run 01_interfaces.go

package main

import (
	"fmt"
	"math"
)

// ── Interface definition ──
type Shape interface {
	Area() float64
	Perimeter() float64
}

// ── Circle implements Shape ──
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// ── Rectangle implements Shape ──
type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// ── Triangle implements Shape ──
type Triangle struct {
	A, B, C float64 // sides
}

func (t Triangle) Area() float64 {
	s := (t.A + t.B + t.C) / 2 // semi-perimeter
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}

func (t Triangle) Perimeter() float64 {
	return t.A + t.B + t.C
}

// ── Functions that accept the interface ──
func printShapeInfo(s Shape) {
	fmt.Printf("  Type: %T\n", s)
	fmt.Printf("  Area: %.2f\n", s.Area())
	fmt.Printf("  Perimeter: %.2f\n", s.Perimeter())
}

func totalArea(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}

func largestShape(shapes []Shape) Shape {
	largest := shapes[0]
	for _, s := range shapes[1:] {
		if s.Area() > largest.Area() {
			largest = s
		}
	}
	return largest
}

func main() {
	// ── Polymorphism: different types, same interface ──
	fmt.Println("=== Polymorphism ===")
	shapes := []Shape{
		Circle{Radius: 5},
		Rectangle{Width: 4, Height: 6},
		Triangle{A: 3, B: 4, C: 5},
	}

	for i, s := range shapes {
		fmt.Printf("\nShape %d:\n", i+1)
		printShapeInfo(s)
	}

	fmt.Printf("\nTotal area: %.2f\n", totalArea(shapes))

	largest := largestShape(shapes)
	fmt.Printf("Largest shape: %T with area %.2f\n", largest, largest.Area())

	// ── Interface variable ──
	fmt.Println("\n=== Interface Variable ===")
	var s Shape
	fmt.Printf("Nil interface: %v, type: %T\n", s, s)

	s = Circle{Radius: 3}
	fmt.Printf("Assigned circle: area = %.2f\n", s.Area())

	s = Rectangle{Width: 10, Height: 5}
	fmt.Printf("Reassigned rect: area = %.2f\n", s.Area())

	// ── Type assertion ──
	fmt.Println("\n=== Type Assertion ===")
	var shape Shape = Circle{Radius: 7}

	// Assert that shape is a Circle
	circle, ok := shape.(Circle)
	if ok {
		fmt.Printf("It's a Circle with radius %.1f\n", circle.Radius)
	}

	// Assert wrong type
	rect, ok := shape.(Rectangle)
	if !ok {
		fmt.Printf("Not a Rectangle: %v\n", rect) // zero value
	}

	// ── Type switch ──
	fmt.Println("\n=== Type Switch ===")
	describeShape(Circle{Radius: 5})
	describeShape(Rectangle{Width: 3, Height: 4})
	describeShape(Triangle{A: 3, B: 4, C: 5})
}

func describeShape(s Shape) {
	switch v := s.(type) {
	case Circle:
		fmt.Printf("Circle: radius=%.1f\n", v.Radius)
	case Rectangle:
		fmt.Printf("Rectangle: %.1fx%.1f, square=%t\n", v.Width, v.Height, v.Width == v.Height)
	case Triangle:
		fmt.Printf("Triangle: sides=%.1f, %.1f, %.1f\n", v.A, v.B, v.C)
	default:
		fmt.Printf("Unknown shape: %T\n", v)
	}
}
