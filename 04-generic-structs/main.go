package main

import "fmt"

// Pair bundles two values of possibly different types together.
// K and V are independent type parameters — they don't have to match.
type Pair[K, V any] struct {
	Key   K
	Value V
}

// String lets Pair satisfy fmt.Stringer.
//
// Note the receiver: (p Pair[K, V]), not (p Pair). Methods on a generic type
// must restate its type parameters on the receiver — but a method can NOT
// introduce type parameters of its own beyond those. Whatever K and V a
// particular Pair was created with, its methods are stuck with those same
// K and V.
func (p Pair[K, V]) String() string {
	return fmt.Sprintf("%v=%v", p.Key, p.Value)
}

// Box holds a single value of any type, with a getter and setter.
type Box[T any] struct {
	value T
}

// NewBox is a plain generic function (not a method) that builds a Box.
// Calling NewBox("hello") lets Go infer T = string for the Box it returns —
// you rarely need to write NewBox[string]("hello") yourself.
func NewBox[T any](v T) *Box[T] {
	return &Box[T]{value: v}
}

func (b *Box[T]) Get() T {
	return b.value
}

func (b *Box[T]) Set(v T) {
	b.value = v
}

func main() {
	p := Pair[string, int]{Key: "age", Value: 30}
	fmt.Println("Pair:", p)

	b := NewBox("hello")
	fmt.Println("Box.Get()           :", b.Get())
	b.Set("world")
	fmt.Println("Box.Get() after Set :", b.Get())

	nb := NewBox(42)
	fmt.Println("Box[int].Get()      :", nb.Get())
}
