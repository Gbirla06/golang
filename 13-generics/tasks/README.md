# Phase 13 — Practice tasks (Generics)

1. **Generic Max slice** — `MaxSlice[T cmp.Ordered](s []T) (T, bool)` for empty vs non-empty.
2. **Generic Stack** — Reimplement `Stack[T]` with `Push`, `Pop`, `Peek`, `Len`.
3. **Keys of map** — `Keys[K comparable, V any](m map[K]V) []K` (order undefined; optionally sort if `K` is `cmp.Ordered`).
4. **Equal slices** — `Equal[T comparable](a, b []T) bool` comparing lengths and elements.
5. **Clone slice** — `Clone[T any](s []T) []T` that does not share backing array with input.
6. **Set with generics** — `Set[T comparable]` type with `Add`, `Has`, `Delete`, `Len`.
7. **Map function** — `MapSlice[T, U any](s []T, f func(T) U) []U` (you already saw this; reimplement from scratch).
8. **Constraint union** — Type parameter constrained to `int | int64 | float64` for a `SumNumbers` function.
9. **Comparable graph edge** — `Edge[T comparable]` struct `From, To T`; slice of edges; build adjacency `map[T][]T`.
10. **Generic cache** — `Cache[K comparable, V any]` with `Get`, `Set`, mutex inside (thread-safe).

**Stretch:** Constrain `K` with `~string` for string-like brand types (type alias exercise).
