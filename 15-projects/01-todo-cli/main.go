// Capstone Project 1: Todo CLI Application
//
// A full-featured command-line todo manager with JSON file persistence.
//
// Usage:
//   go run main.go add "Buy groceries"
//   go run main.go add "Read Go book" --priority high
//   go run main.go list
//   go run main.go done 1
//   go run main.go delete 1
//   go run main.go search "book"
//   go run main.go stats
//
// Run:  go run main.go

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Priority int

const (
	Low Priority = iota
	Medium
	High
)

func (p Priority) String() string {
	return [...]string{"low", "medium", "high"}[p]
}

func (p Priority) Color() string {
	return [...]string{"\033[32m", "\033[33m", "\033[31m"}[p] // green, yellow, red
}

type Todo struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	Priority  Priority  `json:"priority"`
	CreatedAt time.Time `json:"created_at"`
	DoneAt    *time.Time `json:"done_at,omitempty"`
}

type TodoStore struct {
	Todos  []Todo `json:"todos"`
	NextID int    `json:"next_id"`
	file   string
}

const reset = "\033[0m"
const bold = "\033[1m"
const dim = "\033[2m"
const green = "\033[32m"
const cyan = "\033[36m"

func NewTodoStore(file string) *TodoStore {
	store := &TodoStore{file: file, NextID: 1}
	store.load()
	return store
}

func (s *TodoStore) load() {
	data, err := os.ReadFile(s.file)
	if err != nil {
		return
	}
	json.Unmarshal(data, s)
}

func (s *TodoStore) save() error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.file, data, 0644)
}

func (s *TodoStore) Add(title string, priority Priority) Todo {
	todo := Todo{
		ID:        s.NextID,
		Title:     title,
		Priority:  priority,
		CreatedAt: time.Now(),
	}
	s.NextID++
	s.Todos = append(s.Todos, todo)
	s.save()
	return todo
}

func (s *TodoStore) Complete(id int) bool {
	for i := range s.Todos {
		if s.Todos[i].ID == id {
			s.Todos[i].Done = true
			now := time.Now()
			s.Todos[i].DoneAt = &now
			s.save()
			return true
		}
	}
	return false
}

func (s *TodoStore) Delete(id int) bool {
	for i, t := range s.Todos {
		if t.ID == id {
			s.Todos = append(s.Todos[:i], s.Todos[i+1:]...)
			s.save()
			return true
		}
	}
	return false
}

func (s *TodoStore) Search(query string) []Todo {
	var results []Todo
	query = strings.ToLower(query)
	for _, t := range s.Todos {
		if strings.Contains(strings.ToLower(t.Title), query) {
			results = append(results, t)
		}
	}
	return results
}

func printTodos(todos []Todo) {
	if len(todos) == 0 {
		fmt.Println("  No todos found.")
		return
	}
	fmt.Printf("  %s%-4s %-6s %-8s %-30s %s%s\n", bold, "ID", "Status", "Priority", "Title", "Created", reset)
	fmt.Println("  " + strings.Repeat("-", 70))
	for _, t := range todos {
		status := "[ ]"
		titleStyle := ""
		if t.Done {
			status = green + "[x]" + reset
			titleStyle = dim
		}
		fmt.Printf("  %-4d %s  %s%-8s%s %s%-30s%s %s\n",
			t.ID, status,
			t.Priority.Color(), t.Priority, reset,
			titleStyle, t.Title, reset,
			t.CreatedAt.Format("Jan 02 15:04"))
	}
}

func printStats(todos []Todo) {
	total := len(todos)
	done := 0
	byPriority := map[Priority]int{}
	for _, t := range todos {
		if t.Done {
			done++
		}
		byPriority[t.Priority]++
	}
	pending := total - done
	fmt.Printf("\n  %sStats:%s\n", bold, reset)
	fmt.Printf("  Total: %d | Done: %s%d%s | Pending: %d\n",
		total, green, done, reset, pending)
	fmt.Printf("  By priority: High=%d Medium=%d Low=%d\n",
		byPriority[High], byPriority[Medium], byPriority[Low])
	if total > 0 {
		pct := float64(done) / float64(total) * 100
		fmt.Printf("  Completion: %.0f%%\n", pct)
	}
}

func printUsage() {
	fmt.Println(bold + "Todo CLI" + reset + " - A command-line task manager")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  go run main.go " + cyan + "add" + reset + " \"task description\" [--priority low|medium|high]")
	fmt.Println("  go run main.go " + cyan + "list" + reset)
	fmt.Println("  go run main.go " + cyan + "done" + reset + " <id>")
	fmt.Println("  go run main.go " + cyan + "delete" + reset + " <id>")
	fmt.Println("  go run main.go " + cyan + "search" + reset + " \"query\"")
	fmt.Println("  go run main.go " + cyan + "stats" + reset)
}

func main() {
	store := NewTodoStore("/tmp/todos.json")

	if len(os.Args) < 2 {
		printUsage()

		// Demo mode
		fmt.Println("\n" + bold + "--- Demo Mode ---" + reset)
		store.Add("Learn Go basics", Low)
		store.Add("Build a REST API", Medium)
		store.Add("Master concurrency", High)
		store.Add("Write unit tests", Medium)
		store.Add("Deploy to production", High)
		store.Complete(1)
		store.Complete(4)

		fmt.Println("\nAll Todos:")
		printTodos(store.Todos)

		fmt.Println("\nSearch 'Go':")
		printTodos(store.Search("Go"))

		printStats(store.Todos)

		os.Remove("/tmp/todos.json")
		return
	}

	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Usage: add \"task description\" [--priority low|medium|high]")
			return
		}
		title := os.Args[2]
		priority := Medium
		for i, arg := range os.Args {
			if arg == "--priority" && i+1 < len(os.Args) {
				switch os.Args[i+1] {
				case "low":
					priority = Low
				case "high":
					priority = High
				}
			}
		}
		todo := store.Add(title, priority)
		fmt.Printf("Added: [%d] %s (priority: %s)\n", todo.ID, todo.Title, todo.Priority)

	case "list":
		fmt.Println("Todos:")
		printTodos(store.Todos)

	case "done":
		if len(os.Args) < 3 {
			fmt.Println("Usage: done <id>")
			return
		}
		id, _ := strconv.Atoi(os.Args[2])
		if store.Complete(id) {
			fmt.Printf("Marked #%d as done!\n", id)
		} else {
			fmt.Printf("Todo #%d not found\n", id)
		}

	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Usage: delete <id>")
			return
		}
		id, _ := strconv.Atoi(os.Args[2])
		if store.Delete(id) {
			fmt.Printf("Deleted #%d\n", id)
		} else {
			fmt.Printf("Todo #%d not found\n", id)
		}

	case "search":
		if len(os.Args) < 3 {
			fmt.Println("Usage: search \"query\"")
			return
		}
		results := store.Search(os.Args[2])
		fmt.Printf("Search results for %q:\n", os.Args[2])
		printTodos(results)

	case "stats":
		printStats(store.Todos)

	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
	}
}
