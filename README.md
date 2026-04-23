# Go Language: Beginner to Mastery

A comprehensive, hands-on Go learning curriculum with 15 phases, 50+ runnable exercises, and 5 capstone projects.

## Setup

Go 1.24.2 is installed at `~/go-sdk/go`. Add to your PATH:

```bash
export PATH=$HOME/go-sdk/go/bin:$PATH
```

Add the line above to `~/.bashrc` for persistence.

## Curriculum Structure

Each folder contains self-contained, runnable `.go` files with detailed comments explaining every concept.

### Practice tasks (5–10 per chapter)

After you read and run the chapter examples, open that phase’s **`tasks/README.md`**. Each file lists numbered exercises (with optional stretch items). Implement them in the same phase folder (e.g. `task_01.go`) or in a `solutions/` subfolder you create—keep using `go run` / `go test` as usual.

### Beginner

| Phase | Folder | Topics |
|-------|--------|--------|
| 1 | `01-setup/` | Hello World, go commands, modules |
| 2 | `02-basics/` | Variables, types, constants, operators, strings |
| 3 | `03-control-flow/` | if/else, switch, for loops, FizzBuzz, patterns |
| 4 | `04-functions/` | Functions, closures, defer, panic/recover, recursion |
| 5 | `05-data-structures/` | Arrays, slices, maps, pointers, phonebook app |

### Intermediate

| Phase | Folder | Topics |
|-------|--------|--------|
| 6 | `06-structs-and-methods/` | Structs, methods, embedding, JSON tags |
| 7 | `07-interfaces/` | Interfaces, polymorphism, type assertions, plugin system |
| 8 | `08-error-handling/` | Error types, wrapping, errors.Is/As, validation |
| 9 | `09-packages-and-modules/` | Custom packages, modules, project organization |

### Advanced

| Phase | Folder | Topics |
|-------|--------|--------|
| 10 | `10-concurrency/` | Goroutines, channels, select, sync, context, worker pool |
| 11 | `11-file-and-io/` | File I/O, JSON, CSV, HTTP server/client, CLI flags |
| 12 | `12-testing/` | Unit tests, table-driven, benchmarks, fuzzing, 100% coverage |
| 13 | `13-generics/` | Type parameters, constraints, generic data structures |
| 14 | `14-advanced-patterns/` | Reflection, design patterns, embed, unsafe |

### Capstone Projects

| # | Folder | Project |
|---|--------|---------|
| 1 | `15-projects/01-todo-cli/` | CLI todo manager with JSON persistence |
| 2 | `15-projects/02-rest-api/` | RESTful book API with middleware |
| 3 | `15-projects/03-chat-server/` | Concurrent TCP chat server |
| 4 | `15-projects/04-url-shortener/` | HTTP URL shortening service |
| 5 | `15-projects/05-log-analyzer/` | Concurrent log file analyzer with pipelines |

## How to Run

Every exercise is a standalone file:

```bash
cd 02-basics
go run 01_variables.go
```

For multi-package projects (Phase 9):
```bash
cd 09-packages-and-modules
go run main.go
```

For testing (Phase 12):
```bash
cd 12-testing
go test -v -cover          # run tests
go test -bench=.           # run benchmarks
go test -fuzz=FuzzReverse  # run fuzz tests
```

For capstone projects:
```bash
cd 15-projects/01-todo-cli
go run main.go                          # demo mode
go run main.go add "Buy groceries"      # add a todo
go run main.go list                     # list all
```
