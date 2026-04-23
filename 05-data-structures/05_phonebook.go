// Phase 5, Hands-on Challenge: Phonebook Application
//
// Combines: slices, maps, structs, pointers, iteration, sorting.
//
// Run:  go run 05_phonebook.go

//go:build ignore
package main

import (
	"fmt"
	"sort"
	"strings"
)

type Contact struct {
	Name   string
	Phone  string
	Email  string
}

type Phonebook struct {
	contacts []Contact
	byName   map[string]int // name -> index for quick lookup
}

func NewPhonebook() *Phonebook {
	return &Phonebook{
		contacts: []Contact{},
		byName:   make(map[string]int),
	}
}

func (pb *Phonebook) Add(name, phone, email string) {
	name = strings.TrimSpace(name)
	if _, exists := pb.byName[strings.ToLower(name)]; exists {
		fmt.Printf("  '%s' already exists. Use update instead.\n", name)
		return
	}
	pb.contacts = append(pb.contacts, Contact{name, phone, email})
	pb.byName[strings.ToLower(name)] = len(pb.contacts) - 1
	fmt.Printf("  Added: %s\n", name)
}

func (pb *Phonebook) Search(name string) *Contact {
	if idx, ok := pb.byName[strings.ToLower(name)]; ok {
		return &pb.contacts[idx]
	}
	return nil
}

func (pb *Phonebook) Delete(name string) bool {
	key := strings.ToLower(name)
	idx, ok := pb.byName[key]
	if !ok {
		return false
	}
	last := len(pb.contacts) - 1
	if idx != last {
		pb.contacts[idx] = pb.contacts[last]
		pb.byName[strings.ToLower(pb.contacts[idx].Name)] = idx
	}
	pb.contacts = pb.contacts[:last]
	delete(pb.byName, key)
	return true
}

func (pb *Phonebook) ListAll() {
	if len(pb.contacts) == 0 {
		fmt.Println("  Phonebook is empty.")
		return
	}
	sorted := make([]Contact, len(pb.contacts))
	copy(sorted, pb.contacts)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Name < sorted[j].Name
	})
	fmt.Printf("  %-15s %-15s %s\n", "NAME", "PHONE", "EMAIL")
	fmt.Println("  " + strings.Repeat("-", 50))
	for _, c := range sorted {
		fmt.Printf("  %-15s %-15s %s\n", c.Name, c.Phone, c.Email)
	}
}

func (pb *Phonebook) Count() int {
	return len(pb.contacts)
}

func main() {
	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║       Phonebook Application          ║")
	fmt.Println("╚══════════════════════════════════════╝")

	pb := NewPhonebook()

	fmt.Println("\n--- Adding contacts ---")
	pb.Add("Alice", "555-0001", "alice@email.com")
	pb.Add("Bob", "555-0002", "bob@email.com")
	pb.Add("Carol", "555-0003", "carol@email.com")
	pb.Add("Dave", "555-0004", "dave@email.com")
	pb.Add("Eve", "555-0005", "eve@email.com")

	fmt.Println("\n--- All Contacts ---")
	pb.ListAll()
	fmt.Printf("  Total: %d contacts\n", pb.Count())

	fmt.Println("\n--- Search ---")
	if c := pb.Search("carol"); c != nil {
		fmt.Printf("  Found: %s, Phone: %s, Email: %s\n", c.Name, c.Phone, c.Email)
	}

	if c := pb.Search("Frank"); c == nil {
		fmt.Println("  Frank not found")
	}

	fmt.Println("\n--- Duplicate check ---")
	pb.Add("Alice", "555-9999", "alice2@email.com")

	fmt.Println("\n--- Delete Bob ---")
	if pb.Delete("Bob") {
		fmt.Println("  Bob deleted")
	}

	fmt.Println("\n--- Updated List ---")
	pb.ListAll()
	fmt.Printf("  Total: %d contacts\n", pb.Count())
}
