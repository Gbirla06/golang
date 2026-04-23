// Phase 1, Exercise 3: Understanding Go Commands
//
// Key Go commands you'll use constantly:
//
//   go run file.go      -- Compile and run in one step (for development)
//   go build             -- Compile into an executable binary
//   go install           -- Compile and install to $GOPATH/bin
//   go mod init <name>   -- Initialize a new module (creates go.mod)
//   go mod tidy          -- Add missing / remove unused dependencies
//   go fmt               -- Format your code (Go has ONE standard style)
//   go vet               -- Find suspicious code constructs
//   go doc <package>     -- View documentation
//   go env               -- Print Go environment variables
//   go version           -- Print Go version
//
// Try these in your terminal:
//   go run 03_go_commands.go
//   go build 03_go_commands.go       (creates an executable)
//   ./03_go_commands                   (run the binary)
//   go fmt 03_go_commands.go          (auto-format this file)
//   go vet 03_go_commands.go          (check for issues)
//
// Run:  go run 03_go_commands.go

//go:build ignore
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("=== Go Environment Info ===")
	fmt.Printf("Go Version  : %s\n", runtime.Version())
	fmt.Printf("OS          : %s\n", runtime.GOOS)
	fmt.Printf("Architecture: %s\n", runtime.GOARCH)
	fmt.Printf("Num CPUs    : %d\n", runtime.NumCPU())

	fmt.Println("\n=== What you just learned ===")
	fmt.Println("1. Every Go program needs 'package main' and 'func main()'")
	fmt.Println("2. 'import' brings in packages (like 'fmt', 'runtime')")
	fmt.Println("3. 'go run' compiles and runs in one step")
	fmt.Println("4. 'go build' creates an executable binary")
	fmt.Println("5. 'go mod init' starts a new project (module)")
	fmt.Println("6. Go enforces one code style -- use 'go fmt'")
}
