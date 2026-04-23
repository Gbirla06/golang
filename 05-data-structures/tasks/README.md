# Phase 5 — Practice tasks (Arrays, slices, maps, pointers)

1. **Rotate slice** — Function `rotateLeft(s []int, k int) []int` rotating in place or returning new slice.
2. **Dedupe** — Remove duplicates from `[]string` preserving first occurrence order.
3. **Invert map** — Given `map[string]int`, build `map[int][]string` (values become keys; handle collisions).
4. **Word frequency** — Read a multi-line string; `map[string]int` counts; print top 3 words by count.
5. **Pointer swap** — `swap(a, b *int)`; demonstrate in `main`.
6. **2D slice** — Allocate `matrix := make([][]int, n)` each row length `m`, fill with `i+j` pattern.
7. **Subslice copy** — Given slice, copy elements from index `i` to `j` into new slice without sharing backing array (use `append` to new slice from `make`).
8. **Set operations** — Functions `union`, `intersection` on `map[T]struct{}` for `int` keys.
9. **Phonebook CRUD** — Mini version: map name→phone, add/update/delete/list functions.
10. **Merge sorted** — Merge two sorted `[]int` into one sorted slice (two pointers).

**Stretch:** Implement `Filter`, `Map`, `Reduce` for `[]int` without generics (Phase 13 will redo with generics).
