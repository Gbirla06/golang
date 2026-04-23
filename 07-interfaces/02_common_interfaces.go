// Phase 7, Exercise 2: Common Standard Library Interfaces
//
// Go's standard library defines many small, powerful interfaces:
//   fmt.Stringer  -- controls how a type prints
//   sort.Interface -- enables custom sorting
//   error         -- the error interface
//   io.Reader / io.Writer -- for I/O
//
// Run:  go run 02_common_interfaces.go

package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// ── fmt.Stringer interface ──
// type Stringer interface { String() string }

type Color struct {
	R, G, B uint8
}

func (c Color) String() string {
	return fmt.Sprintf("rgb(%d, %d, %d)", c.R, c.G, c.B)
}

type Point struct {
	X, Y float64
}

func (p Point) String() string {
	return fmt.Sprintf("(%.1f, %.1f)", p.X, p.Y)
}

func (p Point) DistanceTo(other Point) float64 {
	dx := p.X - other.X
	dy := p.Y - other.Y
	return math.Sqrt(dx*dx + dy*dy)
}

// ── sort.Interface ──
// type Interface interface {
//     Len() int
//     Less(i, j int) bool
//     Swap(i, j int)
// }

type Student struct {
	Name string
	GPA  float64
}

type ByGPA []Student

func (s ByGPA) Len() int           { return len(s) }
func (s ByGPA) Less(i, j int) bool { return s[i].GPA > s[j].GPA } // descending
func (s ByGPA) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }

type ByName []Student

func (s ByName) Len() int           { return len(s) }
func (s ByName) Less(i, j int) bool { return s[i].Name < s[j].Name }
func (s ByName) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }

// ── Interface composition (embedding interfaces) ──
type Reader interface {
	Read() string
}

type Writer interface {
	Write(data string)
}

type ReadWriter interface {
	Reader
	Writer
}

type FileBuffer struct {
	content strings.Builder
}

func (f *FileBuffer) Read() string {
	return f.content.String()
}

func (f *FileBuffer) Write(data string) {
	f.content.WriteString(data)
}

func main() {
	// ── Stringer ──
	fmt.Println("=== fmt.Stringer ===")
	red := Color{255, 0, 0}
	blue := Color{0, 0, 255}
	fmt.Println("Red:", red)
	fmt.Println("Blue:", blue)

	origin := Point{0, 0}
	p := Point{3, 4}
	fmt.Printf("Origin: %s, Point: %s\n", origin, p)
	fmt.Printf("Distance: %.2f\n", origin.DistanceTo(p))

	// ── sort.Interface ──
	fmt.Println("\n=== sort.Interface ===")
	students := []Student{
		{"Alice", 3.8},
		{"Bob", 3.5},
		{"Carol", 3.9},
		{"Dave", 3.2},
		{"Eve", 3.7},
	}

	sort.Sort(ByGPA(students))
	fmt.Println("Sorted by GPA (descending):")
	for _, s := range students {
		fmt.Printf("  %-8s GPA: %.1f\n", s.Name, s.GPA)
	}

	sort.Sort(ByName(students))
	fmt.Println("\nSorted by Name:")
	for _, s := range students {
		fmt.Printf("  %-8s GPA: %.1f\n", s.Name, s.GPA)
	}

	// sort.Slice (simpler alternative)
	sort.Slice(students, func(i, j int) bool {
		return students[i].GPA < students[j].GPA
	})
	fmt.Println("\nSorted by GPA (ascending, sort.Slice):")
	for _, s := range students {
		fmt.Printf("  %-8s GPA: %.1f\n", s.Name, s.GPA)
	}

	// ── Interface composition ──
	fmt.Println("\n=== Interface Composition ===")
	var rw ReadWriter = &FileBuffer{}
	rw.Write("Hello, ")
	rw.Write("Interface Composition!")
	fmt.Println("Read:", rw.Read())

	// ── Empty interface (any) ──
	fmt.Println("\n=== Empty Interface (any) ===")
	printAnything(42)
	printAnything("hello")
	printAnything(true)
	printAnything([]int{1, 2, 3})
	printAnything(Point{1, 2})
}

func printAnything(v any) {
	fmt.Printf("  Value: %-20v Type: %T\n", v, v)
}
