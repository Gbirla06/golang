// Phase 14, Exercise 2: Design Patterns in Go
//
// Go favors composition over inheritance and simplicity over complexity.
// Here are common patterns adapted to Go idioms.
//
// Run:  go run 02_design_patterns.go

package main

import (
	"fmt"
	"sync"
)

// ══════════════════════════════════════
// Pattern 1: Singleton
// ══════════════════════════════════════
type database struct {
	connection string
}

var (
	dbInstance *database
	dbOnce    sync.Once
)

func GetDB() *database {
	dbOnce.Do(func() {
		fmt.Println("  [Singleton] Creating database connection")
		dbInstance = &database{connection: "postgres://localhost:5432/mydb"}
	})
	return dbInstance
}

func (db *database) Query(sql string) string {
	return fmt.Sprintf("Result of '%s' from %s", sql, db.connection)
}

// ══════════════════════════════════════
// Pattern 2: Factory
// ══════════════════════════════════════
type Animal interface {
	Speak() string
	Name() string
}

type Dog struct{}
func (d Dog) Speak() string { return "Woof!" }
func (d Dog) Name() string  { return "Dog" }

type Cat struct{}
func (c Cat) Speak() string { return "Meow!" }
func (c Cat) Name() string  { return "Cat" }

type Bird struct{}
func (b Bird) Speak() string { return "Tweet!" }
func (b Bird) Name() string  { return "Bird" }

func NewAnimal(animalType string) (Animal, error) {
	switch animalType {
	case "dog":
		return Dog{}, nil
	case "cat":
		return Cat{}, nil
	case "bird":
		return Bird{}, nil
	default:
		return nil, fmt.Errorf("unknown animal: %s", animalType)
	}
}

// ══════════════════════════════════════
// Pattern 3: Observer
// ══════════════════════════════════════
type Event struct {
	Type    string
	Payload interface{}
}

type EventHandler func(Event)

type EventBus struct {
	mu       sync.RWMutex
	handlers map[string][]EventHandler
}

func NewEventBus() *EventBus {
	return &EventBus{handlers: make(map[string][]EventHandler)}
}

func (eb *EventBus) Subscribe(eventType string, handler EventHandler) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	eb.handlers[eventType] = append(eb.handlers[eventType], handler)
}

func (eb *EventBus) Publish(event Event) {
	eb.mu.RLock()
	defer eb.mu.RUnlock()
	for _, handler := range eb.handlers[event.Type] {
		handler(event)
	}
}

// ══════════════════════════════════════
// Pattern 4: Strategy
// ══════════════════════════════════════
type SortStrategy func([]int) []int

func BubbleSort(data []int) []int {
	n := len(data)
	result := make([]int, n)
	copy(result, data)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if result[j] > result[j+1] {
				result[j], result[j+1] = result[j+1], result[j]
			}
		}
	}
	return result
}

func InsertionSort(data []int) []int {
	result := make([]int, len(data))
	copy(result, data)
	for i := 1; i < len(result); i++ {
		key := result[i]
		j := i - 1
		for j >= 0 && result[j] > key {
			result[j+1] = result[j]
			j--
		}
		result[j+1] = key
	}
	return result
}

type Sorter struct {
	strategy SortStrategy
}

func (s *Sorter) SetStrategy(strategy SortStrategy) {
	s.strategy = strategy
}

func (s *Sorter) Sort(data []int) []int {
	return s.strategy(data)
}

// ══════════════════════════════════════
// Pattern 5: Decorator (middleware)
// ══════════════════════════════════════
type HandlerFunc func(string) string

func WithLogging(fn HandlerFunc) HandlerFunc {
	return func(input string) string {
		fmt.Printf("  [LOG] Input: %q\n", input)
		result := fn(input)
		fmt.Printf("  [LOG] Output: %q\n", result)
		return result
	}
}

func WithValidation(fn HandlerFunc) HandlerFunc {
	return func(input string) string {
		if input == "" {
			return "ERROR: empty input"
		}
		return fn(input)
	}
}

func processData(input string) string {
	return fmt.Sprintf("Processed: %s", input)
}

// ══════════════════════════════════════
// Pattern 6: Builder
// ══════════════════════════════════════
type Server struct {
	Host     string
	Port     int
	Protocol string
	MaxConns int
	TLS      bool
}

type ServerBuilder struct {
	server Server
}

func NewServerBuilder() *ServerBuilder {
	return &ServerBuilder{
		server: Server{
			Host:     "localhost",
			Port:     8080,
			Protocol: "http",
			MaxConns: 100,
		},
	}
}

func (b *ServerBuilder) Host(host string) *ServerBuilder {
	b.server.Host = host
	return b
}

func (b *ServerBuilder) Port(port int) *ServerBuilder {
	b.server.Port = port
	return b
}

func (b *ServerBuilder) WithTLS() *ServerBuilder {
	b.server.TLS = true
	b.server.Protocol = "https"
	return b
}

func (b *ServerBuilder) MaxConns(n int) *ServerBuilder {
	b.server.MaxConns = n
	return b
}

func (b *ServerBuilder) Build() Server {
	return b.server
}

func main() {
	// ── Singleton ──
	fmt.Println("=== Singleton ===")
	db1 := GetDB()
	db2 := GetDB() // same instance, no second creation
	fmt.Println(db1.Query("SELECT 1"))
	fmt.Printf("Same instance? %t\n", db1 == db2)

	// ── Factory ──
	fmt.Println("\n=== Factory ===")
	for _, kind := range []string{"dog", "cat", "bird", "fish"} {
		animal, err := NewAnimal(kind)
		if err != nil {
			fmt.Printf("  %s: %v\n", kind, err)
		} else {
			fmt.Printf("  %s says: %s\n", animal.Name(), animal.Speak())
		}
	}

	// ── Observer ──
	fmt.Println("\n=== Observer (Event Bus) ===")
	bus := NewEventBus()

	bus.Subscribe("user.created", func(e Event) {
		fmt.Printf("  [Email] Welcome email sent to %v\n", e.Payload)
	})
	bus.Subscribe("user.created", func(e Event) {
		fmt.Printf("  [Analytics] New user tracked: %v\n", e.Payload)
	})
	bus.Subscribe("order.placed", func(e Event) {
		fmt.Printf("  [Fulfillment] Processing order: %v\n", e.Payload)
	})

	bus.Publish(Event{Type: "user.created", Payload: "alice@example.com"})
	bus.Publish(Event{Type: "order.placed", Payload: "ORDER-123"})

	// ── Strategy ──
	fmt.Println("\n=== Strategy ===")
	data := []int{64, 34, 25, 12, 22, 11, 90}
	sorter := &Sorter{}

	sorter.SetStrategy(BubbleSort)
	fmt.Println("Bubble sort:", sorter.Sort(data))

	sorter.SetStrategy(InsertionSort)
	fmt.Println("Insertion sort:", sorter.Sort(data))

	// ── Decorator ──
	fmt.Println("\n=== Decorator (Middleware) ===")
	handler := WithLogging(WithValidation(processData))

	handler("hello")
	fmt.Println()
	result := handler("")
	fmt.Println("Result:", result)

	// ── Builder ──
	fmt.Println("\n=== Builder ===")
	server := NewServerBuilder().
		Host("api.example.com").
		Port(443).
		WithTLS().
		MaxConns(1000).
		Build()

	fmt.Printf("Server: %s://%s:%d (TLS=%t, MaxConns=%d)\n",
		server.Protocol, server.Host, server.Port, server.TLS, server.MaxConns)
}
