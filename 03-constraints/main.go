package main

import (
	"cmp"
	"fmt"
)

// Number is a custom constraint: a union of the numeric types we want to
// allow. The `|` means "int OR int64 OR float64".
type Number interface {
	int | int64 | float64
}

// Sum works on any slice whose element type satisfies Number.
func Sum[T Number](s []T) T {
	var total T
	for _, v := range s {
		total += v
	}
	return total
}

// Score is a distinct named type whose underlying type is int.
type Score int

// FlexibleNumber uses ~int (not int) so that named types like Score — whose
// *underlying* type is int — are also permitted, not just the literal type
// "int" itself. Without the ~, SumFlexible would reject []Score entirely.
type FlexibleNumber interface {
	~int | ~int64 | ~float64
}

func SumFlexible[T FlexibleNumber](s []T) T {
	var total T
	for _, v := range s {
		total += v
	}
	return total
}

// Max uses the standard library's cmp.Ordered constraint (package "cmp",
// Go 1.21+), which permits any type supporting < <= > >= — ints, floats,
// and strings.strings are compared using their unicode charachers 
func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func main() {
	fmt.Println("Sum(ints)   :", Sum([]int{1, 2, 3}))
	fmt.Println("Sum(floats) :", Sum([]float64{1.5, 2.5}))

	scores := []Score{10, 20, 30}
	// Works because Score's underlying type is int, and FlexibleNumber uses ~int.
	fmt.Println("SumFlexible(scores) :", SumFlexible(scores))

	fmt.Println(`Max(3, 7)        :`, Max(3, 7))
	fmt.Println(`Max("go", "fun") :`, Max("go", "fun"))
}
