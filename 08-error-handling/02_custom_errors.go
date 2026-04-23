// Phase 8, Exercise 2: Custom Error Types and Error Wrapping
//
// Custom error types carry structured data beyond just a message.
// Error wrapping (%w) creates error chains for debugging.
// errors.Is() checks if an error matches a specific error.
// errors.As() extracts a specific error type from the chain.
//
// Run:  go run 02_custom_errors.go

package main

import (
	"errors"
	"fmt"
	"time"
)

// ── Sentinel errors ──
var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
)

// ── Custom error type ──
type ValidationError struct {
	Field   string
	Value   interface{}
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed on field %q (value: %v): %s",
		e.Field, e.Value, e.Message)
}

// ── Another custom error with more context ──
type HTTPError struct {
	StatusCode int
	Status     string
	URL        string
	Timestamp  time.Time
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("HTTP %d %s: %s at %s",
		e.StatusCode, e.Status, e.URL, e.Timestamp.Format("15:04:05"))
}

func (e *HTTPError) IsServerError() bool {
	return e.StatusCode >= 500
}

// ── Functions that produce errors ──

func validateUser(name, email string, age int) error {
	if name == "" {
		return &ValidationError{Field: "name", Value: name, Message: "cannot be empty"}
	}
	if len(name) < 2 {
		return &ValidationError{Field: "name", Value: name, Message: "too short (min 2 chars)"}
	}
	if age < 0 || age > 150 {
		return &ValidationError{Field: "age", Value: age, Message: "must be between 0 and 150"}
	}
	if email == "" {
		return &ValidationError{Field: "email", Value: email, Message: "cannot be empty"}
	}
	return nil
}

func fetchUser(id int) (string, error) {
	if id <= 0 {
		return "", fmt.Errorf("fetchUser(%d): %w", id, ErrNotFound)
	}
	if id == 999 {
		return "", fmt.Errorf("fetchUser(%d): %w", id, ErrForbidden)
	}
	return fmt.Sprintf("User_%d", id), nil
}

func getProfile(id int) (string, error) {
	name, err := fetchUser(id)
	if err != nil {
		// Wrap the error with more context using %w
		return "", fmt.Errorf("getProfile: %w", err)
	}
	return fmt.Sprintf("Profile of %s", name), nil
}

func fetchData(url string) error {
	if url == "https://api.example.com/down" {
		return &HTTPError{
			StatusCode: 503,
			Status:     "Service Unavailable",
			URL:        url,
			Timestamp:  time.Now(),
		}
	}
	if url == "https://api.example.com/secret" {
		return fmt.Errorf("access denied: %w", ErrUnauthorized)
	}
	return nil
}

func main() {
	// ── Sentinel errors and errors.Is ──
	fmt.Println("=== errors.Is (checking error chain) ===")
	_, err := getProfile(-1)
	fmt.Println("Error:", err)
	fmt.Println("Is ErrNotFound?", errors.Is(err, ErrNotFound))

	_, err = getProfile(999)
	fmt.Println("\nError:", err)
	fmt.Println("Is ErrForbidden?", errors.Is(err, ErrForbidden))
	fmt.Println("Is ErrNotFound?", errors.Is(err, ErrNotFound))

	// ── Custom error types and errors.As ──
	fmt.Println("\n=== Validation Errors ===")
	testCases := []struct{ name, email string; age int }{
		{"", "a@b.com", 25},
		{"A", "a@b.com", 25},
		{"Alice", "a@b.com", -5},
		{"Bob", "", 30},
		{"Carol", "c@d.com", 28},
	}

	for _, tc := range testCases {
		err := validateUser(tc.name, tc.email, tc.age)
		if err != nil {
			fmt.Printf("  Error: %v\n", err)

			// Extract the custom error type using errors.As
			var valErr *ValidationError
			if errors.As(err, &valErr) {
				fmt.Printf("    -> Field: %s, Value: %v\n", valErr.Field, valErr.Value)
			}
		} else {
			fmt.Printf("  Valid: name=%s, email=%s, age=%d\n", tc.name, tc.email, tc.age)
		}
	}

	// ── HTTP errors ──
	fmt.Println("\n=== HTTP Errors ===")
	urls := []string{
		"https://api.example.com/data",
		"https://api.example.com/down",
		"https://api.example.com/secret",
	}

	for _, url := range urls {
		err := fetchData(url)
		if err != nil {
			fmt.Printf("  %s: %v\n", url, err)

			var httpErr *HTTPError
			if errors.As(err, &httpErr) {
				fmt.Printf("    -> Status: %d, Server error? %t\n",
					httpErr.StatusCode, httpErr.IsServerError())
			}

			if errors.Is(err, ErrUnauthorized) {
				fmt.Println("    -> Need authentication!")
			}
		} else {
			fmt.Printf("  %s: OK\n", url)
		}
	}

	// ── Error chain unwrapping ──
	fmt.Println("\n=== Error Chain ===")
	_, err = getProfile(-1)
	fmt.Println("Full error:", err)

	unwrapped := errors.Unwrap(err)
	fmt.Println("Unwrapped 1:", unwrapped)

	unwrapped = errors.Unwrap(unwrapped)
	fmt.Println("Unwrapped 2:", unwrapped)
}
