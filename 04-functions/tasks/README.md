# Phase 4 — Practice tasks (Functions)

1. **MinMax** — Function returning `(min, max int)` for `[]int` (empty slice: document behavior or return error).
2. **Variadic average** — `Average(nums ...float64) float64` guarding empty variadic args.
3. **Defer order** — Program demonstrating three `defer` prints; predict order then run to verify.
4. **Closure counter** — `makeCounter(start int) func() int` returning increasing ints from `start`.
5. **Retry wrapper** — Higher-order function `withRetry(n int, f func() error) error` calling `f` up to `n` times.
6. **Safe divide** — `div(a, b float64) (float64, error)`; no panic.
7. **Fibonacci memo** — Closure or map memoizing `fib(n)` for `n <= 40`.
8. **Named returns** — `ParseDimensions(s string) (w, h int, err error)` parsing `"10x20"` with `strings.Split` and `strconv.Atoi`.
9. **Recover middleware** — `runSafely(fn func())` defer/recover printing panic value as string.
10. **Recursive power** — `pow(base, exp int) int` for non-negative `exp` only.

**Stretch:** Trampoline or iterative `gcd` + unit-style checks in `main` with expected values.
