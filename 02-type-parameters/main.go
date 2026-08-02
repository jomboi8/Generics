package main

import "fmt"

// First returns the first element of a slice of any type.
// T is the type parameter; "any" is the constraint, meaning "no restriction —
// T can be literally any type".
func First[T any](s []T) T {
	return s[0]
}

// Contains reports whether target is present in s.
// T must satisfy "comparable" here, because the body uses == to compare
// elements — and == only works on types Go considers comparable.
func Contains[T comparable](s []T, target T) bool {
	for _, v := range s {
		if v == target {
			return true
		}
	}
	return false
}

func main() {
	ints := []int{10, 20, 30}
	words := []string{"go", "is", "fun"}

	// Type inference: Go looks at the argument's type (ints is []int) and
	// fills in T = int automatically. No need to write First[int](ints).
	fmt.Println("First(ints)  :", First(ints))
	fmt.Println("First(words) :", First(words))

	// Explicit instantiation: you can always spell out the type parameter
	// yourself. Rarely required, but useful when Go has nothing to infer
	// from (e.g. a function whose type only appears in its return value).
	fmt.Println("First[string] (explicit) :", First[string](words))

	fmt.Println(`Contains(ints, 20)      :`, Contains(ints, 20))
	fmt.Println(`Contains(words, "zig")  :`, Contains(words, "zig"))
}
