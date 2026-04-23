# Phase 14 — Practice tasks (Advanced patterns)

1. **Reflect struct walk** — Given `any`, if struct, print exported field names and kinds using `reflect`.
2. **Tag parser** — Read `validate` tags from struct fields into a slice of rules (string split only).
3. **embed template** — Add `//go:embed greeting.txt` and print embedded string from main.
4. **unsafe size** — Print `unsafe.Sizeof` for your struct before/after reordering fields to reduce padding.
5. **Singleton test** — Prove two `GetInstance()` calls return same pointer (compare addresses).
6. **Factory registry** — `map[string]func() Animal` returning different concrete types behind one interface.
7. **Middleware chain** — Chain three `http.Handler` wrappers logging method, path, and elapsed time.
8. **pprof 30s** — Run `import _ "net/http/pprof"` and `go tool pprof` against `/debug/pprof/profile?seconds=5` on a sample busy loop (document steps in comments).
9. **go generate stub** — File with `//go:generate echo "generated"` (or stringer) — run `go generate ./...`.
10. **Build tag file** — Separate `dev.go` / `prod.go` with different `const APIURL` using build tags; build both ways.

**Stretch:** Read `runtime.ReadMemStats` before/after allocating a large slice; print `Alloc` delta.

**Caution:** Avoid `unsafe.Pointer` arithmetic; stay with `Sizeof`, `Offsetof`, `Alignof` only unless you know the rules.
