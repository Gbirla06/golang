# Phase 1 — Practice tasks (Setup & Hello World)

Complete these in order inside `01-setup/` (or your own `solutions/` subfolder). Each task should compile with `go run`.

1. **Personal greeting** — Write `task_greeting.go` that prints your full name on one line and your city on the next using `fmt.Println`.
2. **Formatted profile** — Using `fmt.Printf`, print name (string), age (int), and height in feet (float64) in one sentence with correct verbs (`%s`, `%d`, `%.1f`).
3. **Module check** — Run `go env GOROOT GOPATH` and paste the output into a comment at the top of a small program that prints “Go env OK”.
4. **Build a binary** — Run `go build` on `01_hello.go`, run the produced executable from the shell, then delete the binary.
5. **Second module** — Create a sibling folder `practice-setup` with `go mod init example.com/practice-setup`, add `main.go` with Hello World, and run it.
6. **Comment scavenger hunt** — Open `03_go_commands.go`, list every imported package in a comment in a new file `task_imports.go` that imports only `fmt` and prints “done”.
7. **ASCII banner** — Print a 3-line ASCII art “GO” using `fmt.Println` (no external libs).
8. **Version line** — Print the Go version at runtime using `runtime.Version()` (import `runtime`).

**Stretch:** Add a `Makefile` or shell script with targets `run`, `fmt`, `vet` for your practice folder.
