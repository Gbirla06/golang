# Phase 8 — Practice tasks (Errors)

1. **Sentinel** — `var ErrNegative = errors.New("negative")`; function `Sqrt(x float64) (float64, error)` using it.
2. **Wrapped chain** — `fmt.Errorf("load user: %w", ErrNotFound)`; caller uses `errors.Is`.
3. **Custom type** — `type ValidationError struct{ Field, Reason string }` with `Error() string`; use `errors.As`.
4. **Multi-error join** — Collect slice of errors validating email (non-empty, contains `@`); return combined message (use `errors.Join` if Go 1.20+ or manual join).
5. **Parse int** — `parsePositiveInt(s string) (int, error)` with distinct messages for empty, non-numeric, negative.
6. **HTTP-ish errors** — Type with `Code int` and `Msg string`; helper `IsNotFound(err error) bool` using `As`.
7. **No panic file** — Open file; on error return wrapped error; defer close only after successful open (pattern practice).
8. **Recover boundary** — `runJob(fn func())` logs panic string and continues (no crash).
9. **Error decision** — Document in comments when you’d return `error` vs `panic` for the same failure.
10. **Unwrap loop** — Print each error in a chain using `errors.Unwrap` in a `for` loop.

**Stretch:** Implement `Unwrap() error` on a custom error type for nested `As`/`Is` behavior.
