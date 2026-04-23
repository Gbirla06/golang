// Capstone Project 4: URL Shortener
//
// An HTTP-based URL shortener service.
//   POST /shorten  {"url": "https://example.com"}  -> returns short code
//   GET  /{code}   -> redirects to original URL
//   GET  /api/urls -> lists all shortened URLs
//   GET  /api/stats/{code} -> stats for a specific URL
//
// Run:  go run main.go

package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type URLEntry struct {
	Code      string    `json:"code"`
	OrigURL   string    `json:"original_url"`
	ShortURL  string    `json:"short_url"`
	Clicks    int       `json:"clicks"`
	CreatedAt time.Time `json:"created_at"`
}

type URLStore struct {
	mu      sync.RWMutex
	entries map[string]*URLEntry // code -> entry
}

func NewURLStore() *URLStore {
	return &URLStore{entries: make(map[string]*URLEntry)}
}

func (s *URLStore) Shorten(url, baseURL string) *URLEntry {
	code := generateCode(url)

	s.mu.Lock()
	defer s.mu.Unlock()

	if entry, exists := s.entries[code]; exists {
		return entry
	}

	entry := &URLEntry{
		Code:      code,
		OrigURL:   url,
		ShortURL:  baseURL + "/" + code,
		CreatedAt: time.Now(),
	}
	s.entries[code] = entry
	return entry
}

func (s *URLStore) Resolve(code string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.entries[code]
	if !ok {
		return "", false
	}
	entry.Clicks++
	return entry.OrigURL, true
}

func (s *URLStore) GetStats(code string) (*URLEntry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.entries[code]
	return entry, ok
}

func (s *URLStore) GetAll() []*URLEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*URLEntry, 0, len(s.entries))
	for _, e := range s.entries {
		result = append(result, e)
	}
	return result
}

func generateCode(url string) string {
	hash := md5.Sum([]byte(url))
	return hex.EncodeToString(hash[:])[:6]
}

var store *URLStore

func main() {
	store = NewURLStore()
	baseURL := "http://localhost:8081"

	mux := http.NewServeMux()
	mux.HandleFunc("/shorten", handleShorten(baseURL))
	mux.HandleFunc("/api/urls", handleListURLs)
	mux.HandleFunc("/api/stats/", handleURLStats)
	mux.HandleFunc("/", handleRedirect)

	server := &http.Server{Addr: ":8081", Handler: mux}

	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║      URL Shortener Service           ║")
	fmt.Println("╚══════════════════════════════════════╝")
	fmt.Printf("\nListening on %s\n", baseURL)
	fmt.Println("\nEndpoints:")
	fmt.Println("  POST /shorten       - Shorten a URL")
	fmt.Println("  GET  /{code}        - Redirect to original")
	fmt.Println("  GET  /api/urls      - List all URLs")
	fmt.Println("  GET  /api/stats/{c} - Stats for code")

	go func() {
		time.Sleep(200 * time.Millisecond)
		demoURLShortener(baseURL)
		time.Sleep(200 * time.Millisecond)
		server.Close()
	}()

	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		fmt.Println("Error:", err)
	}
}

func handleShorten(baseURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "url is required"})
			return
		}
		entry := store.Shorten(req.URL, baseURL)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(entry)
	}
}

func handleRedirect(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimPrefix(r.URL.Path, "/")
	if code == "" || code == "favicon.ico" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"service": "URL Shortener", "version": "1.0"})
		return
	}

	url, ok := store.Resolve(code)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "URL not found"})
		return
	}
	http.Redirect(w, r, url, http.StatusFound)
}

func handleListURLs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	entries := store.GetAll()
	json.NewEncoder(w).Encode(map[string]interface{}{
		"count": len(entries),
		"urls":  entries,
	})
}

func handleURLStats(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimPrefix(r.URL.Path, "/api/stats/")
	entry, ok := store.GetStats(code)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entry)
}

func demoURLShortener(baseURL string) {
	fmt.Println("\n--- Demo ---")

	urls := []string{
		"https://go.dev/doc/tutorial/getting-started",
		"https://github.com/golang/go",
		"https://pkg.go.dev/",
	}

	for _, u := range urls {
		body := strings.NewReader(fmt.Sprintf(`{"url":"%s"}`, u))
		resp, err := http.Post(baseURL+"/shorten", "application/json", body)
		if err != nil {
			continue
		}
		var entry URLEntry
		json.NewDecoder(resp.Body).Decode(&entry)
		resp.Body.Close()
		fmt.Printf("  %s -> %s\n", entry.OrigURL, entry.ShortURL)
	}

	fmt.Println("\nAll URLs:")
	resp, _ := http.Get(baseURL + "/api/urls")
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	var out interface{}
	json.Unmarshal(body, &out)
	pretty, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(pretty))
}
