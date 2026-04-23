// Capstone Project 3: Chat Server
//
// A concurrent TCP chat server using goroutines and channels.
// Multiple clients can connect, send messages, and see messages from others.
//
// Run the server:  go run main.go
// Connect clients: nc localhost 9000  (in separate terminals)
// Or in demo mode: just run it to see simulated chat
//
// Concepts used: goroutines, channels, select, sync, net

package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

type Client struct {
	Name    string
	Conn    net.Conn
	Writer  *bufio.Writer
	Joined  time.Time
}

type Message struct {
	From    string
	Content string
	Time    time.Time
}

type ChatServer struct {
	mu       sync.RWMutex
	clients  map[string]*Client
	messages chan Message
	join     chan *Client
	leave    chan *Client
	history  []Message
}

func NewChatServer() *ChatServer {
	return &ChatServer{
		clients:  make(map[string]*Client),
		messages: make(chan Message, 100),
		join:     make(chan *Client),
		leave:    make(chan *Client),
		history:  make([]Message, 0),
	}
}

func (s *ChatServer) Run() {
	for {
		select {
		case client := <-s.join:
			s.mu.Lock()
			s.clients[client.Name] = client
			s.mu.Unlock()
			s.broadcast(Message{
				From:    "SERVER",
				Content: fmt.Sprintf("%s joined the chat (%d online)", client.Name, len(s.clients)),
				Time:    time.Now(),
			})

		case client := <-s.leave:
			s.mu.Lock()
			delete(s.clients, client.Name)
			s.mu.Unlock()
			client.Conn.Close()
			s.broadcast(Message{
				From:    "SERVER",
				Content: fmt.Sprintf("%s left the chat (%d online)", client.Name, len(s.clients)),
				Time:    time.Now(),
			})

		case msg := <-s.messages:
			s.mu.Lock()
			if len(s.history) >= 50 {
				s.history = s.history[1:]
			}
			s.history = append(s.history, msg)
			s.mu.Unlock()
			s.broadcast(msg)
		}
	}
}

func (s *ChatServer) broadcast(msg Message) {
	formatted := fmt.Sprintf("[%s] %s: %s\n", msg.Time.Format("15:04:05"), msg.From, msg.Content)
	fmt.Print(formatted)

	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, client := range s.clients {
		client.Writer.WriteString(formatted)
		client.Writer.Flush()
	}
}

func (s *ChatServer) HandleClient(conn net.Conn) {
	writer := bufio.NewWriter(conn)
	reader := bufio.NewScanner(conn)

	writer.WriteString("Welcome to Go Chat! Enter your name: ")
	writer.Flush()

	if !reader.Scan() {
		conn.Close()
		return
	}
	name := strings.TrimSpace(reader.Text())
	if name == "" {
		name = fmt.Sprintf("Guest-%d", time.Now().UnixNano()%1000)
	}

	client := &Client{
		Name:   name,
		Conn:   conn,
		Writer: writer,
		Joined: time.Now(),
	}

	s.join <- client

	// Send history
	s.mu.RLock()
	for _, msg := range s.history {
		fmt.Fprintf(writer, "[%s] %s: %s\n", msg.Time.Format("15:04:05"), msg.From, msg.Content)
	}
	writer.Flush()
	s.mu.RUnlock()

	for reader.Scan() {
		text := strings.TrimSpace(reader.Text())
		if text == "" {
			continue
		}
		if text == "/quit" {
			break
		}
		if text == "/who" {
			s.mu.RLock()
			fmt.Fprintf(writer, "Online (%d):", len(s.clients))
			for name := range s.clients {
				fmt.Fprintf(writer, " %s", name)
			}
			fmt.Fprintln(writer)
			writer.Flush()
			s.mu.RUnlock()
			continue
		}
		s.messages <- Message{From: name, Content: text, Time: time.Now()}
	}

	s.leave <- client
}

func main() {
	server := NewChatServer()
	go server.Run()

	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║      TCP Chat Server                 ║")
	fmt.Println("╚══════════════════════════════════════╝")
	fmt.Println("\nListening on :9000")
	fmt.Println("Connect with: nc localhost 9000")
	fmt.Println("Commands: /who (list users), /quit (leave)")

	listener, err := net.Listen("tcp", ":9000")
	if err != nil {
		fmt.Println("Error:", err)

		// If port in use, run demo instead
		fmt.Println("\n--- Running Demo Mode ---")
		runDemo(server)
		return
	}
	defer listener.Close()

	// Run demo and stop after demo
	go func() {
		time.Sleep(200 * time.Millisecond)
		runDemoWithServer(server)

		time.Sleep(500 * time.Millisecond)
		fmt.Println("\n--- Demo complete. Press Ctrl+C to stop. ---")
		listener.Close()
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			break
		}
		go server.HandleClient(conn)
	}
}

func runDemoWithServer(server *ChatServer) {
	fmt.Println("\n--- Simulating chat ---")

	// Simulate users
	server.join <- &Client{Name: "Alice", Conn: &noopConn{}, Writer: bufio.NewWriter(&noopWriter{}), Joined: time.Now()}
	time.Sleep(100 * time.Millisecond)

	server.join <- &Client{Name: "Bob", Conn: &noopConn{}, Writer: bufio.NewWriter(&noopWriter{}), Joined: time.Now()}
	time.Sleep(100 * time.Millisecond)

	server.messages <- Message{From: "Alice", Content: "Hey everyone!", Time: time.Now()}
	time.Sleep(100 * time.Millisecond)

	server.messages <- Message{From: "Bob", Content: "Hi Alice! Learning Go?", Time: time.Now()}
	time.Sleep(100 * time.Millisecond)

	server.messages <- Message{From: "Alice", Content: "Yes! Concurrency is amazing!", Time: time.Now()}
	time.Sleep(100 * time.Millisecond)
}

func runDemo(server *ChatServer) {
	runDemoWithServer(server)
}

// No-op implementations for demo mode
type noopConn struct{}
func (n *noopConn) Read(b []byte) (int, error)         { return 0, nil }
func (n *noopConn) Write(b []byte) (int, error)        { return len(b), nil }
func (n *noopConn) Close() error                       { return nil }
func (n *noopConn) LocalAddr() net.Addr                { return nil }
func (n *noopConn) RemoteAddr() net.Addr               { return nil }
func (n *noopConn) SetDeadline(t time.Time) error      { return nil }
func (n *noopConn) SetReadDeadline(t time.Time) error  { return nil }
func (n *noopConn) SetWriteDeadline(t time.Time) error { return nil }

type noopWriter struct{}
func (n *noopWriter) Write(b []byte) (int, error) { return len(b), nil }
