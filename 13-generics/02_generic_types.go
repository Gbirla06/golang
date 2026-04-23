// Phase 13, Exercise 2: Generic Types (Structs, Linked List, Cache, Set)
//
// Generics can parameterize types too -- not just functions.
//
// Run:  go run 02_generic_types.go

package main

import (
	"fmt"
	"strings"
)

// ── Generic Stack ──
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item, true
}

func (s *Stack[T]) Peek() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	return s.items[len(s.items)-1], true
}

func (s *Stack[T]) Size() int { return len(s.items) }
func (s *Stack[T]) IsEmpty() bool { return len(s.items) == 0 }

// ── Generic Linked List ──
type Node[T any] struct {
	Value T
	Next  *Node[T]
}

type LinkedList[T any] struct {
	Head *Node[T]
	size int
}

func (ll *LinkedList[T]) Prepend(value T) {
	ll.Head = &Node[T]{Value: value, Next: ll.Head}
	ll.size++
}

func (ll *LinkedList[T]) Append(value T) {
	newNode := &Node[T]{Value: value}
	if ll.Head == nil {
		ll.Head = newNode
	} else {
		current := ll.Head
		for current.Next != nil {
			current = current.Next
		}
		current.Next = newNode
	}
	ll.size++
}

func (ll *LinkedList[T]) Size() int { return ll.size }

func (ll *LinkedList[T]) ToSlice() []T {
	result := make([]T, 0, ll.size)
	current := ll.Head
	for current != nil {
		result = append(result, current.Value)
		current = current.Next
	}
	return result
}

// ── Generic Set ──
type Set[T comparable] struct {
	items map[T]struct{}
}

func NewSet[T comparable]() *Set[T] {
	return &Set[T]{items: make(map[T]struct{})}
}

func (s *Set[T]) Add(item T) {
	s.items[item] = struct{}{}
}

func (s *Set[T]) Remove(item T) {
	delete(s.items, item)
}

func (s *Set[T]) Contains(item T) bool {
	_, ok := s.items[item]
	return ok
}

func (s *Set[T]) Size() int { return len(s.items) }

func (s *Set[T]) Values() []T {
	result := make([]T, 0, len(s.items))
	for k := range s.items {
		result = append(result, k)
	}
	return result
}

func (s *Set[T]) Union(other *Set[T]) *Set[T] {
	result := NewSet[T]()
	for k := range s.items {
		result.Add(k)
	}
	for k := range other.items {
		result.Add(k)
	}
	return result
}

func (s *Set[T]) Intersection(other *Set[T]) *Set[T] {
	result := NewSet[T]()
	for k := range s.items {
		if other.Contains(k) {
			result.Add(k)
		}
	}
	return result
}

// ── Generic Pair ──
type Pair[A, B any] struct {
	First  A
	Second B
}

func NewPair[A, B any](a A, b B) Pair[A, B] {
	return Pair[A, B]{First: a, Second: b}
}

func main() {
	// ── Stack ──
	fmt.Println("=== Generic Stack ===")
	intStack := &Stack[int]{}
	intStack.Push(10)
	intStack.Push(20)
	intStack.Push(30)
	fmt.Println("Size:", intStack.Size())

	if val, ok := intStack.Peek(); ok {
		fmt.Println("Peek:", val)
	}

	for !intStack.IsEmpty() {
		val, _ := intStack.Pop()
		fmt.Println("Popped:", val)
	}

	strStack := &Stack[string]{}
	strStack.Push("hello")
	strStack.Push("world")
	val, _ := strStack.Pop()
	fmt.Println("String stack popped:", val)

	// ── Linked List ──
	fmt.Println("\n=== Generic Linked List ===")
	list := &LinkedList[int]{}
	list.Append(1)
	list.Append(2)
	list.Append(3)
	list.Prepend(0)
	fmt.Println("List:", list.ToSlice())
	fmt.Println("Size:", list.Size())

	strList := &LinkedList[string]{}
	strList.Append("Go")
	strList.Append("is")
	strList.Append("awesome")
	fmt.Println("String list:", strings.Join(strList.ToSlice(), " "))

	// ── Set ──
	fmt.Println("\n=== Generic Set ===")
	s1 := NewSet[int]()
	s1.Add(1)
	s1.Add(2)
	s1.Add(3)
	s1.Add(2) // duplicate
	fmt.Println("Set1:", s1.Values(), "Size:", s1.Size())
	fmt.Println("Contains 2:", s1.Contains(2))
	fmt.Println("Contains 5:", s1.Contains(5))

	s2 := NewSet[int]()
	s2.Add(2)
	s2.Add(3)
	s2.Add(4)

	union := s1.Union(s2)
	inter := s1.Intersection(s2)
	fmt.Println("Union:", union.Values())
	fmt.Println("Intersection:", inter.Values())

	// ── Pair ──
	fmt.Println("\n=== Generic Pair ===")
	p1 := NewPair("name", 42)
	fmt.Printf("Pair: (%v, %v)\n", p1.First, p1.Second)

	p2 := NewPair(3.14, true)
	fmt.Printf("Pair: (%v, %v)\n", p2.First, p2.Second)
}
