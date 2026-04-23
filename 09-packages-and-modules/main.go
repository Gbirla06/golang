// Phase 9: Packages and Modules
//
// This main program imports and uses our custom packages:
//   - mathutils: math utility functions
//   - stringutils: string manipulation functions
//
// Key concepts:
//   - Exported = Uppercase first letter (accessible from other packages)
//   - Unexported = lowercase first letter (private to the package)
//   - go.mod defines the module path (used in imports)
//   - init() functions run automatically before main()
//
// Run:  go run main.go

package main

import (
	"fmt"

	"09-packages-and-modules/mathutils"
	"09-packages-and-modules/stringutils"
)

func main() {
	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║   Packages & Modules Demo            ║")
	fmt.Println("╚══════════════════════════════════════╝")

	// ── Using mathutils ──
	fmt.Println("\n=== mathutils Package ===")
	fmt.Printf("Abs(-42) = %.0f\n", mathutils.Abs(-42))
	fmt.Printf("Max(10, 20) = %.0f\n", mathutils.Max(10, 20))
	fmt.Printf("Min(10, 20) = %.0f\n", mathutils.Min(10, 20))
	fmt.Printf("Clamp(15, 0, 10) = %.0f\n", mathutils.Clamp(15, 0, 10))

	fmt.Println("\nPrime checks:")
	for _, n := range []int{2, 7, 10, 17, 25, 97} {
		fmt.Printf("  IsPrime(%d) = %t\n", n, mathutils.IsPrime(n))
	}

	fmt.Printf("\nFactorial(10) = %d\n", mathutils.Factorial(10))
	fmt.Printf("GCD(48, 18) = %d\n", mathutils.GCD(48, 18))
	fmt.Printf("LCM(12, 8) = %d\n", mathutils.LCM(12, 8))

	// ── Using stringutils ──
	fmt.Println("\n=== stringutils Package ===")
	fmt.Printf("Reverse(\"Hello\") = %q\n", stringutils.Reverse("Hello"))
	fmt.Printf("Reverse(\"Go 🚀\") = %q\n", stringutils.Reverse("Go 🚀"))

	fmt.Println("\nPalindrome checks:")
	words := []string{"racecar", "hello", "A man a plan a canal Panama", "Go"}
	for _, w := range words {
		fmt.Printf("  IsPalindrome(%q) = %t\n", w, stringutils.IsPalindrome(w))
	}

	fmt.Printf("\nWordCount(\"the quick brown fox\") = %d\n",
		stringutils.WordCount("the quick brown fox"))
	fmt.Printf("Capitalize(\"hello world\") = %q\n",
		stringutils.Capitalize("hello world"))
	fmt.Printf("Truncate(\"Hello, World!\", 8) = %q\n",
		stringutils.Truncate("Hello, World!", 8))

	// ── About packages ──
	fmt.Println("\n=== Package Rules ===")
	fmt.Println("1. Package name = directory name (convention)")
	fmt.Println("2. Uppercase first letter = Exported (public)")
	fmt.Println("3. lowercase first letter = unexported (private)")
	fmt.Println("4. Import path = module path + package path")
	fmt.Println("5. init() functions run before main()")
	// mathutils.isEven(4)  // ERROR: unexported function
}
