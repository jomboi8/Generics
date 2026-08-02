package main

import "fmt"

// Map applies f to every element of s and returns a new slice of the results.
// T and U are allowed to differ, so Map can change the element type entirely
// (e.g. []int -> []string), not just transform values within the same type.
func Map[T, U any](s []T, f func(T) U) []U {
	result := make([]U, len(s))
	for i, v := range s {
		result[i] = f(v)
	}
	return result
}

// Filter returns a new slice containing only the elements for which keep
// returns true. Unlike Map, the element type can't change — a filtered []T
// is still a []T, just shorter (or equal length).
func Filter[T any](s []T, keep func(T) bool) []T {
	var result []T
	for _, v := range s {
		if keep(v) {
			result = append(result, v)
		}
	}
	return result
}

// Reduce folds s down to a single value of type U, starting from initial and
// combining one element at a time with f.
func Reduce[T, U any](s []T, initial U, f func(acc U, v T) U) U {
	acc := initial
	for _, v := range s {
		acc = f(acc, v)
	}
	return acc
}

func main() {
	nums := []int{1, 2, 3, 4, 5, 6}

	doubled := Map(nums, func(n int) int { return n * 2 })
	fmt.Println("Map (double)        :", doubled)

	labels := Map(nums, func(n int) string { return fmt.Sprintf("n%d", n) })
	fmt.Println("Map (int -> string) :", labels)

	evens := Filter(nums, func(n int) bool { return n%2 == 0 })
	fmt.Println("Filter (evens)      :", evens)

	sum := Reduce(nums, 0, func(acc, n int) int { return acc + n })
	fmt.Println("Reduce (sum)        :", sum)
}
