package main

import "fmt"

// Stack is a generic last-in-first-out collection. It only needs "any"
// because nothing inside Stack ever compares two elements to each other.
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

// Pop removes and returns the top item. ok is false if the stack was empty,
// in which case v is T's zero value.
func (s *Stack[T]) Pop() (v T, ok bool) {
	if len(s.items) == 0 {
		return v, false
	}
	last := len(s.items) - 1
	v = s.items[last]
	s.items = s.items[:last]
	return v, true
}

func (s *Stack[T]) Len() int {
	return len(s.items)
}

// Set is a collection of unique values. It requires "comparable" instead of
// "any" because its items are used as map keys, which Go only allows for
// comparable types.
type Set[T comparable] struct {
	items map[T]struct{}
}

func NewSet[T comparable]() *Set[T] {
	return &Set[T]{items: make(map[T]struct{})}
}

func (s *Set[T]) Add(v T) {
	s.items[v] = struct{}{}
}

func (s *Set[T]) Contains(v T) bool {
	_, ok := s.items[v]
	return ok
}

func (s *Set[T]) Len() int {
	return len(s.items)
}

func main() {
	var s Stack[string]
	s.Push("a")
	s.Push("b")
	s.Push("c")
	for s.Len() > 0 {
		v, _ := s.Pop()
		fmt.Println("Popped:", v)
	}

	set := NewSet[int]()
	set.Add(1)
	set.Add(2)
	set.Add(1) // duplicate, silently ignored
	fmt.Println("Set length      :", set.Len())
	fmt.Println("Set contains 2  :", set.Contains(2))
	fmt.Println("Set contains 99 :", set.Contains(99))
}
