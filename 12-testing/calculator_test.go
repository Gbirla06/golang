// Phase 12: Testing in Go
//
// Test file naming convention: xxx_test.go
// Test function naming: TestXxx(t *testing.T)
// Run tests: go test
// Run verbose: go test -v
// Run specific: go test -run TestAdd
// Run coverage: go test -cover
// Run benchmarks: go test -bench=.
//
// Table-driven tests are the Go idiom for testing multiple cases.

package main

import (
	"math"
	"testing"
)

// ── Basic test ──
func TestAdd(t *testing.T) {
	result := Add(2, 3)
	if result != 5 {
		t.Errorf("Add(2, 3) = %f; want 5", result)
	}
}

func TestSubtract(t *testing.T) {
	result := Subtract(10, 3)
	if result != 7 {
		t.Errorf("Subtract(10, 3) = %f; want 7", result)
	}
}

// ── Table-driven tests (Go's preferred pattern) ──
func TestMultiply(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		expected float64
	}{
		{"positive", 3, 4, 12},
		{"zero", 5, 0, 0},
		{"negative", -3, 4, -12},
		{"both negative", -3, -4, 12},
		{"decimals", 2.5, 4, 10},
		{"large", 1000000, 1000000, 1e12},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Multiply(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("Multiply(%f, %f) = %f; want %f",
					tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

// ── Testing errors ──
func TestDivide(t *testing.T) {
	tests := []struct {
		name      string
		a, b      float64
		expected  float64
		expectErr bool
	}{
		{"normal", 10, 2, 5, false},
		{"decimal result", 10, 3, 3.3333333333333335, false},
		{"divide by zero", 10, 0, 0, true},
		{"zero numerator", 0, 5, 0, false},
		{"negative", -10, 2, -5, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Divide(tt.a, tt.b)
			if tt.expectErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if result != tt.expected {
					t.Errorf("Divide(%f, %f) = %f; want %f",
						tt.a, tt.b, result, tt.expected)
				}
			}
		})
	}
}

// ── Test with helper function ──
func TestSqrt(t *testing.T) {
	tests := []struct {
		input    float64
		expected float64
		hasErr   bool
	}{
		{4, 2, false},
		{16, 4, false},
		{0, 0, false},
		{2, math.Sqrt(2), false},
		{-1, 0, true},
		{-100, 0, true},
	}

	for _, tt := range tests {
		result, err := Sqrt(tt.input)
		if tt.hasErr {
			if err == nil {
				t.Errorf("Sqrt(%f) expected error, got nil", tt.input)
			}
		} else {
			if err != nil {
				t.Errorf("Sqrt(%f) unexpected error: %v", tt.input, err)
			}
			if math.Abs(result-tt.expected) > 1e-10 {
				t.Errorf("Sqrt(%f) = %f; want %f", tt.input, result, tt.expected)
			}
		}
	}
}

// ── Test IsPrime ──
func TestIsPrime(t *testing.T) {
	primes := []int{2, 3, 5, 7, 11, 13, 17, 19, 23, 97}
	notPrimes := []int{0, 1, 4, 6, 8, 9, 10, 15, 25, 100}

	for _, p := range primes {
		if !IsPrime(p) {
			t.Errorf("IsPrime(%d) = false; want true", p)
		}
	}

	for _, np := range notPrimes {
		if IsPrime(np) {
			t.Errorf("IsPrime(%d) = true; want false", np)
		}
	}
}

// ── Test Fibonacci ──
func TestFibonacci(t *testing.T) {
	expected := []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34, 55}
	for i, want := range expected {
		got := Fibonacci(i)
		if got != want {
			t.Errorf("Fibonacci(%d) = %d; want %d", i, got, want)
		}
	}
}

// ── Test Reverse ──
func TestReverse(t *testing.T) {
	tests := []struct {
		input, expected string
	}{
		{"hello", "olleh"},
		{"", ""},
		{"a", "a"},
		{"Go", "oG"},
		{"racecar", "racecar"},
		{"Hello, 世界", "界世 ,olleH"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := Reverse(tt.input)
			if result != tt.expected {
				t.Errorf("Reverse(%q) = %q; want %q", tt.input, result, tt.expected)
			}
		})
	}
}

// ── Benchmark tests ──
func BenchmarkFibonacci10(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Fibonacci(10)
	}
}

func BenchmarkFibonacci30(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Fibonacci(30)
	}
}

func BenchmarkIsPrime(b *testing.B) {
	for i := 0; i < b.N; i++ {
		IsPrime(7919) // large prime
	}
}

func BenchmarkReverse(b *testing.B) {
	s := "Hello, World! This is a benchmark test string."
	for i := 0; i < b.N; i++ {
		Reverse(s)
	}
}

// ── Fuzz test (Go 1.18+) ──
func FuzzReverse(f *testing.F) {
	// Seed corpus
	f.Add("hello")
	f.Add("世界")
	f.Add("")
	f.Add("racecar")

	f.Fuzz(func(t *testing.T, s string) {
		rev := Reverse(s)
		doubleRev := Reverse(rev)
		if s != doubleRev {
			t.Errorf("Reverse(Reverse(%q)) = %q; want %q", s, doubleRev, s)
		}
		if len(rev) != len(s) {
			t.Errorf("len(Reverse(%q)) = %d; want %d", s, len(rev), len(s))
		}
	})
}
