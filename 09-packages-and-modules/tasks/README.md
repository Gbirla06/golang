# Phase 9 — Practice tasks (Packages & modules)

1. **New package** — Under `09-packages-and-modules`, add `pkg/slug` with `Slugify(s string) string` (lowercase, replace spaces with `-`, unexported helpers).
2. **Export rule** — One exported `ParseVersion(s string) (major, minor int, err error)` using unexported `splitParts`.
3. **Internal consumer** — Import `slug` from `cmd/demo/main.go` (new folder) OR from existing `main.go` with a new subcommand-style `main` in `cmd/slugdemo/main.go` — if module path is awkward, use `09-packages-and-modules/slug` as package in same module.
4. **go mod tidy** — Add a tiny external dep (e.g. `github.com/google/uuid` or `golang.org/x/text`) in a scratch file, run `go get`, run `go mod tidy`, inspect `go.sum`.
5. **Init side effect** — Package with `init()` appending to a package-level slice; import from `main` and print slice length.
6. **Rename module** — Copy pattern: document steps to `go mod edit -module new/path` (dry-run on paper or duplicate module).
7. **Test build tags** — File `debug.go` with `//go:build debug` and `release.go` with `//go:build !debug`; build with `-tags debug` (optional advanced).
8. **Multi-package layout** — Sketch tree: `internal/app`, `pkg/api` — write one sentence each for what belongs where.
9. **Version constant** — Package-level `const Version = "0.1.0"` in `pkg/version`; print from main.
10. **Replace directive** — Read `go help mod edit` for `-replace`; describe when you’d use a local replace.

**Stretch:** Publish-ready `README` section listing `go install ./cmd/...` pattern for a CLI.
