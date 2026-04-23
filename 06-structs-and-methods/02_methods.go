// Phase 6, Exercise 2: Methods
//
// Methods are functions with a special "receiver" argument.
// Syntax: func (receiver Type) MethodName(params) returnType { }
//
// Two kinds of receivers:
//   Value receiver:   func (r Type) Method()   -- works on a copy
//   Pointer receiver: func (r *Type) Method()  -- works on the original
//
// Rule of thumb: use pointer receivers when you need to modify the struct
// or when the struct is large (to avoid copying).
//
// Run:  go run 02_methods.go

package main

import (
	"fmt"
	"math"
)

type Circle struct {
	Radius float64
}

type Rectangle struct {
	Width, Height float64
}

// Value receiver -- doesn't modify the original
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// Stringer interface -- controls how the struct prints
func (c Circle) String() string {
	return fmt.Sprintf("Circle(r=%.2f)", c.Radius)
}

// Pointer receiver -- can modify the original
func (c *Circle) Scale(factor float64) {
	c.Radius *= factor
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func (r Rectangle) IsSquare() bool {
	return r.Width == r.Height
}

func (r Rectangle) String() string {
	return fmt.Sprintf("Rect(%.1fx%.1f)", r.Width, r.Height)
}

// ── Constructor pattern ──
func NewCircle(radius float64) *Circle {
	if radius < 0 {
		radius = 0
	}
	return &Circle{Radius: radius}
}

func NewRectangle(w, h float64) *Rectangle {
	return &Rectangle{Width: w, Height: h}
}

// ── Bank account demonstrating pointer receivers ──
type BankAccount struct {
	Owner   string
	Balance float64
}

func NewBankAccount(owner string, initial float64) *BankAccount {
	return &BankAccount{Owner: owner, Balance: initial}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be positive, got %.2f", amount)
	}
	a.Balance += amount
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be positive")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: balance=%.2f, requested=%.2f", a.Balance, amount)
	}
	a.Balance -= amount
	return nil
}

func (a BankAccount) String() string {
	return fmt.Sprintf("[%s: $%.2f]", a.Owner, a.Balance)
}

func main() {
	// ── Shapes ──
	fmt.Println("=== Circle ===")
	c := NewCircle(5)
	fmt.Println(c)
	fmt.Printf("Area: %.2f\n", c.Area())
	fmt.Printf("Perimeter: %.2f\n", c.Perimeter())

	c.Scale(2) // pointer receiver modifies original
	fmt.Printf("After Scale(2): %s, Area: %.2f\n", c, c.Area())

	fmt.Println("\n=== Rectangle ===")
	r := NewRectangle(4, 6)
	fmt.Println(r)
	fmt.Printf("Area: %.2f\n", r.Area())
	fmt.Printf("Perimeter: %.2f\n", r.Perimeter())
	fmt.Printf("Is square? %t\n", r.IsSquare())

	sq := NewRectangle(5, 5)
	fmt.Printf("%s is square? %t\n", sq, sq.IsSquare())

	// ── Bank account ──
	fmt.Println("\n=== Bank Account ===")
	acct := NewBankAccount("Alice", 1000)
	fmt.Println("Initial:", acct)

	acct.Deposit(500)
	fmt.Println("After deposit $500:", acct)

	err := acct.Withdraw(200)
	if err == nil {
		fmt.Println("After withdraw $200:", acct)
	}

	err = acct.Withdraw(5000)
	if err != nil {
		fmt.Println("Error:", err)
	}

	err = acct.Deposit(-100)
	if err != nil {
		fmt.Println("Error:", err)
	}

	// ── Value vs pointer receiver demo ──
	fmt.Println("\n=== Value vs Pointer Receiver ===")
	c2 := Circle{Radius: 3}

	// Value receiver -- calling on value or pointer both work
	fmt.Println("Area (value receiver):", c2.Area())

	// Pointer receiver -- Go auto-takes address
	c2.Scale(2)
	fmt.Println("After Scale(2):", c2.Radius) // 6
}
