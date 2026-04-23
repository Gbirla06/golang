// Capstone Project 2: REST API Server
//
// A complete REST API with:
//   - CRUD operations for books
//   - JSON request/response
//   - Middleware (logging, CORS)
//   - In-memory database with sync.RWMutex
//   - Error handling
//
// Endpoints:
//   GET    /api/books       -- list all books
//   GET    /api/books/{id}  -- get one book
//   POST   /api/books       -- create a book
//   PUT    /api/books/{id}  -- update a book
//   DELETE /api/books/{id}  -- delete a book
//   GET    /api/stats       -- API statistics
//
// Run:  go run main.go
// Then test with curl from another terminal.

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year,omitempty"`
}

type BookStore struct {
	mu     sync.RWMutex
	books  map[int]Book
	nextID int
}

type APIResponse struct {
	Status string      `json:"status"`
	Data   interface{} `json:"data,omitempty"`
	Error  string      `json:"error,omitempty"`
	Count  int         `json:"count,omitempty"`
}

var (
	store        *BookStore
	requestCount int
	countMu      sync.Mutex
	startTime    time.Time
)

func NewBookStore() *BookStore {
	s := &BookStore{books: make(map[int]Book), nextID: 1}
	s.Create(Book{Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015})
	s.Create(Book{Title: "Go in Action", Author: "William Kennedy", Year: 2015})
	s.Create(Book{Title: "Concurrency in Go", Author: "Katherine Cox-Buday", Year: 2017})
	return s
}

func (s *BookStore) GetAll() []Book {
	s.mu.RLock()
	defer s.mu.RUnlock()
	books := make([]Book, 0, len(s.books))
	for _, b := range s.books {
		books = append(books, b)
	}
	return books
}

func (s *BookStore) GetByID(id int) (Book, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.books[id]
	return b, ok
}

func (s *BookStore) Create(b Book) Book {
	s.mu.Lock()
	defer s.mu.Unlock()
	b.ID = s.nextID
	s.nextID++
	s.books[b.ID] = b
	return b
}

func (s *BookStore) Update(id int, b Book) (Book, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.books[id]; !ok {
		return Book{}, false
	}
	b.ID = id
	s.books[id] = b
	return b, true
}

func (s *BookStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.books[id]; !ok {
		return false
	}
	delete(s.books, id)
	return true
}

func main() {
	store = NewBookStore()
	startTime = time.Now()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/books", loggingMiddleware(handleBooks))
	mux.HandleFunc("/api/books/", loggingMiddleware(handleBookByID))
	mux.HandleFunc("/api/stats", loggingMiddleware(handleStats))

	addr := ":8080"
	server := &http.Server{Addr: addr, Handler: mux}

	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║      REST API Server                 ║")
	fmt.Println("╚══════════════════════════════════════╝")
	fmt.Printf("\nListening on http://localhost%s\n", addr)
	fmt.Println("\nEndpoints:")
	fmt.Println("  GET/POST   /api/books")
	fmt.Println("  GET/PUT/DELETE /api/books/{id}")
	fmt.Println("  GET /api/stats")

	go func() {
		time.Sleep(200 * time.Millisecond)
		demoRequests()
		fmt.Println("\n--- Demo complete ---")
		server.Close()
	}()

	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		countMu.Lock()
		requestCount++
		countMu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		next(w, r)
		log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start))
	}
}

func handleBooks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		books := store.GetAll()
		writeJSON(w, http.StatusOK, APIResponse{Status: "ok", Data: books, Count: len(books)})
	case http.MethodPost:
		var book Book
		if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
			writeJSON(w, http.StatusBadRequest, APIResponse{Status: "error", Error: "invalid JSON"})
			return
		}
		if book.Title == "" {
			writeJSON(w, http.StatusBadRequest, APIResponse{Status: "error", Error: "title required"})
			return
		}
		created := store.Create(book)
		writeJSON(w, http.StatusCreated, APIResponse{Status: "ok", Data: created})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{Status: "error", Error: "method not allowed"})
	}
}

func handleBookByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/books/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{Status: "error", Error: "invalid ID"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		book, ok := store.GetByID(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, APIResponse{Status: "error", Error: "not found"})
			return
		}
		writeJSON(w, http.StatusOK, APIResponse{Status: "ok", Data: book})
	case http.MethodPut:
		var book Book
		json.NewDecoder(r.Body).Decode(&book)
		updated, ok := store.Update(id, book)
		if !ok {
			writeJSON(w, http.StatusNotFound, APIResponse{Status: "error", Error: "not found"})
			return
		}
		writeJSON(w, http.StatusOK, APIResponse{Status: "ok", Data: updated})
	case http.MethodDelete:
		if !store.Delete(id) {
			writeJSON(w, http.StatusNotFound, APIResponse{Status: "error", Error: "not found"})
			return
		}
		writeJSON(w, http.StatusOK, APIResponse{Status: "ok", Data: "deleted"})
	}
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	countMu.Lock()
	cnt := requestCount
	countMu.Unlock()
	writeJSON(w, http.StatusOK, APIResponse{
		Status: "ok",
		Data: map[string]interface{}{
			"requests":   cnt,
			"books":      len(store.GetAll()),
			"uptime":     time.Since(startTime).String(),
			"started_at": startTime.Format(time.RFC3339),
		},
	})
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func demoRequests() {
	fmt.Println("\n--- Demo: GET /api/books ---")
	fetchAndPrint("http://localhost:8080/api/books")

	fmt.Println("\n--- Demo: GET /api/books/1 ---")
	fetchAndPrint("http://localhost:8080/api/books/1")

	fmt.Println("\n--- Demo: GET /api/stats ---")
	fetchAndPrint("http://localhost:8080/api/stats")
}

func fetchAndPrint(url string) {
	resp, err := http.Get(url)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var out interface{}
	json.Unmarshal(body, &out)
	pretty, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(pretty))
}
