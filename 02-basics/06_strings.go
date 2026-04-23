// Phase 2, Exercise 6: Strings and the strings Package
//
// Strings in Go are immutable sequences of bytes (UTF-8 encoded).
// The `strings` package provides many useful string operations.
//
// Run:  go run 06_strings.go

//go:build ignore
package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	// ── String Basics ──
	fmt.Println("=== String Basics ===")
	greeting := "Hello, World!"
	fmt.Println(greeting)
	fmt.Printf("Length (bytes): %d\n", len(greeting))
	fmt.Printf("First byte: %d (char: %c)\n", greeting[0], greeting[0])

	// String concatenation
	first := "Go"
	second := "Lang"
	combined := first + " " + second
	fmt.Println("Concatenated:", combined)

	// Multi-line strings with backticks (raw string literal)
	raw := `This is a raw string.
No escape sequences: \n \t are literal.
Good for regex, JSON, multi-line text.`
	fmt.Println("\n" + raw)

	// ── Strings are immutable ──
	fmt.Println("\n=== Immutability ===")
	s := "Hello"
	// s[0] = 'h'  // ERROR: strings are immutable
	// To modify, convert to []byte or []rune, modify, convert back
	b := []byte(s)
	b[0] = 'h'
	modified := string(b)
	fmt.Printf("Original: %s, Modified: %s\n", s, modified)

	// ── Unicode and Runes ──
	fmt.Println("\n=== Unicode / Runes ===")
	emoji := "Hello, 世界! 🌍"
	fmt.Println(emoji)
	fmt.Printf("Byte length: %d\n", len(emoji))
	fmt.Printf("Rune count:  %d\n", utf8.RuneCountInString(emoji))

	// Iterating with range gives runes (Unicode code points)
	fmt.Println("\nIterating with range (rune by rune):")
	for i, ch := range emoji {
		fmt.Printf("  index=%2d rune=%c (U+%04X)\n", i, ch, ch)
	}

	// ── strings Package Functions ──
	fmt.Println("\n=== strings Package ===")
	text := "  Hello, Go Programmers!  "

	fmt.Printf("Original: %q\n", text)
	fmt.Printf("ToUpper:  %q\n", strings.ToUpper(text))
	fmt.Printf("ToLower:  %q\n", strings.ToLower(text))
	fmt.Printf("TrimSpace:%q\n", strings.TrimSpace(text))
	fmt.Printf("Trim(x):  %q\n", strings.Trim("xxHelloxx", "x"))

	fmt.Printf("\nContains 'Go': %t\n", strings.Contains(text, "Go"))
	fmt.Printf("HasPrefix '  H': %t\n", strings.HasPrefix(text, "  H"))
	fmt.Printf("HasSuffix '!  ': %t\n", strings.HasSuffix(text, "!  "))
	fmt.Printf("Index of 'Go': %d\n", strings.Index(text, "Go"))
	fmt.Printf("Count of 'o': %d\n", strings.Count(text, "o"))

	// Replace
	replaced := strings.Replace("go go go", "go", "Go", 2) // replace first 2
	fmt.Printf("\nReplace first 2: %q\n", replaced)
	replacedAll := strings.ReplaceAll("go go go", "go", "Go")
	fmt.Printf("ReplaceAll:      %q\n", replacedAll)

	// Split and Join
	csv := "apple,banana,cherry,date"
	fruits := strings.Split(csv, ",")
	fmt.Printf("\nSplit %q: %v\n", csv, fruits)

	joined := strings.Join(fruits, " | ")
	fmt.Printf("Join with ' | ': %s\n", joined)

	// Repeat
	fmt.Printf("\nRepeat 'Go! ' x3: %s\n", strings.Repeat("Go! ", 3))

	// Builder for efficient string concatenation
	fmt.Println("\n=== strings.Builder (efficient concat) ===")
	var builder strings.Builder
	for i := 0; i < 5; i++ {
		fmt.Fprintf(&builder, "item%d ", i)
	}
	result := builder.String()
	fmt.Println("Built:", result)

	// EqualFold (case-insensitive comparison)
	fmt.Println("\n=== Case-Insensitive Compare ===")
	fmt.Printf("EqualFold('Go', 'go'): %t\n", strings.EqualFold("Go", "go"))
	fmt.Printf("EqualFold('Go', 'GO'): %t\n", strings.EqualFold("Go", "GO"))
}
