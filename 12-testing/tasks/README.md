# Phase 12 — Practice tasks (Testing)

Work in `12-testing/` or duplicate `calculator` patterns in `practice/` with `_test.go` files.

1. **Table test** — Add tests for `Subtract` / `Multiply` style functions with table-driven `t.Run` names.
2. **Helper** — Extract `assertEq(t, got, want)` calling `t.Helper()`; use in two tests.
3. **Subtests** — One `TestParse` with subtests for `"ok"`, `"empty"`, `"bad"` inputs.
4. **Benchmark compare** — Two algorithms (e.g. linear search vs map lookup); benchmark both; compare `ns/op`.
5. **Coverage goal** — Run `go test -cover`; add tests until a chosen package reaches ≥90% coverage.
6. **Fuzz** — Fuzz a `Sanitize(s string) string` that strips non-alphanumerics; assert invariants (e.g. length bounds).
7. **Parallel tests** — `t.Parallel()` in independent subtests; document when **not** to use parallel.
8. **Temp file** — Test that writes a file using `t.TempDir()` and reads it back.
9. **HTTP test** — `httptest.NewServer` + `http.Get`; assert status and body substring.
10. **Mock interface** — Define `TimeProvider` interface; fake implementation returning fixed time; inject into function under test.

**Stretch:** Example test using `testing/synctest` or build-tag integration test (if on recent Go, skip if unavailable).
