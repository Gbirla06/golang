// Phase 11, Exercise 4: HTTP Server and Client
//
// net/http is Go's built-in HTTP package -- no framework needed.
// This demo starts a server and queries it with an HTTP client.
//
// Run:  go run 04_http_server.go

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type APIResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Time    string      `json:"time"`
}

func main() {
	// ── Set up routes ──
	mux := http.NewServeMux()

	mux.HandleFunc("/", handleHome)
	mux.HandleFunc("/api/hello", handleHello)
	mux.HandleFunc("/api/time", handleTime)
	mux.HandleFunc("/api/users", handleUsers)

	// ── Start server in goroutine ──
	server := &http.Server{Addr: ":9090", Handler: mux}
	go func() {
		fmt.Println("Server starting on http://localhost:9090")
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			fmt.Println("Server error:", err)
		}
	}()
	time.Sleep(100 * time.Millisecond) // wait for server to start

	// ── HTTP Client: query our own server ──
	fmt.Println("\n=== HTTP Client Requests ===")

	// GET /
	fmt.Println("\n--- GET / ---")
	getAndPrint("http://localhost:9090/")

	// GET /api/hello?name=Gopher
	fmt.Println("\n--- GET /api/hello?name=Gopher ---")
	getAndPrint("http://localhost:9090/api/hello?name=Gopher")

	// GET /api/time
	fmt.Println("\n--- GET /api/time ---")
	getAndPrint("http://localhost:9090/api/time")

	// GET /api/users
	fmt.Println("\n--- GET /api/users ---")
	getAndPrint("http://localhost:9090/api/users")

	// Shutdown
	fmt.Println("\nServer demo complete. Shutting down.")
	server.Close()
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to Go HTTP Server!\nMethod: %s\nPath: %s\nHost: %s\n",
		r.Method, r.URL.Path, r.Host)
}

func handleHello(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "World"
	}
	sendJSON(w, http.StatusOK, APIResponse{
		Status:  "success",
		Message: fmt.Sprintf("Hello, %s!", name),
		Time:    time.Now().Format(time.RFC3339),
	})
}

func handleTime(w http.ResponseWriter, r *http.Request) {
	sendJSON(w, http.StatusOK, APIResponse{
		Status:  "success",
		Message: "Current server time",
		Data:    map[string]string{"time": time.Now().Format(time.RFC3339)},
		Time:    time.Now().Format(time.RFC3339),
	})
}

func handleUsers(w http.ResponseWriter, r *http.Request) {
	users := []map[string]interface{}{
		{"id": 1, "name": "Alice", "email": "alice@example.com"},
		{"id": 2, "name": "Bob", "email": "bob@example.com"},
		{"id": 3, "name": "Carol", "email": "carol@example.com"},
	}
	sendJSON(w, http.StatusOK, APIResponse{
		Status:  "success",
		Message: "User list",
		Data:    users,
		Time:    time.Now().Format(time.RFC3339),
	})
}

func sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func getAndPrint(url string) {
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("Status: %s\nBody:\n%s", resp.Status, string(body))
}
