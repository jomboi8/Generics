package main

import (
	"cmp"
	"fmt"
)

// Number constrains the toolkit to types that support arithmetic (+).
// We define our own constraint here instead of reusing cmp.Ordered because
// cmp.Ordered also includes string — and summing strings would really mean
// "concatenate", which isn't what Sum/Average should claim to do.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Min returns the smaller of a and b.
// cmp.Ordered (standard library, package "cmp") covers any type with
// < <= > >=, which is all Min/Max need — no arithmetic required.
func Min[T cmp.Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

// Max returns the larger of a and b.
func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// Sum adds every element of s.
func Sum[T Number](s []T) T {
	var total T
	for _, v := range s {
		total += v
	}
	return total
}

// Average returns the mean of s as a float64. Returns 0 for an empty slice
// rather than dividing by zero.
func Average[T Number](s []T) float64 {
	if len(s) == 0 {
		return 0
	}
	return float64(Sum(s)) / float64(len(s))
}

func main() {
	fmt.Println("Min(4, 9) :", Min(4, 9))
	fmt.Println("Max(4, 9) :", Max(4, 9))

	nums := []float64{2.5, 3.5, 4.0}
	fmt.Println("Sum(nums)     :", Sum(nums))
	fmt.Println("Average(nums) :", Average(nums))
}
