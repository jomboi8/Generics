package main

// Number is a constraint that permits any numeric type this package sums.
type Number interface {
	int64 | float64
}

// SumNumbers adds all the values in m, for any map whose values satisfy Number.
// One function replaces SumInts and SumFloats — and works for any future
// numeric type without writing a new function.
func SumNumbers[K comparable, V Number](m map[K]V) V {
	var total V
	for _, v := range m {
		total += v
	}
	return total
}
