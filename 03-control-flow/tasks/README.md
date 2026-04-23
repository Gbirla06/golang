# Phase 3 — Practice tasks (Control flow)

1. **Grade switch** — Read an `int` score (hard-coded); `switch` print grade A–F (use ranges via `switch { case score >= 90: ... }`).
2. **Leap year** — Function `isLeapYear(y int) bool` using `if` rules (divisible by 4, not 100 unless 400).
3. **Multiplication table** — Nested loops: print 1×1 through 12×12 in aligned columns (width 4).
4. **Sum 1..n** — Read `n` (hard-coded); `for` loop sum; compare with `n*(n+1)/2`.
5. **Break outer** — Labeled loop: find first `i,j` in `0..9` with `i*j == 48`; print pair and `break` outer.
6. **Continue filter** — Print all numbers 1–30 not divisible by 3 using `continue`.
7. **Type switch** — Function `describe(v interface{})` printing kind for `int`, `string`, `bool`, default.
8. **Menu simulator** — `for` loop with `switch` on string command `add`, `list`, `quit` (use `bufio` or hard-coded slice of commands to simulate).
9. **Prime in range** — Print all primes between 50 and 100 using your own `isPrime` (reuse ideas from `05_prime_checker.go` but rewrite).
10. **Hollow square** — Input side `n`; print hollow `*` square (border only).

**Stretch:** Number guessing game: secret number, `for` loop, `fmt.Scan` or hard-coded “guesses” slice for testing.
