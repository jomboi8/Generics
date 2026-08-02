package main

import "fmt"

func main() {
	ints := map[string]int64{"alice": 100, "john": 78, "meier": 62}
	floats := map[string]float64{"first": 35.98, "second": 26.99}

	fmt.Println("Without generics (one function per type):")
	fmt.Println("  SumInts(ints)     :", SumInts(ints))
	fmt.Println("  SumFloats(floats) :", SumFloats(floats))

	fmt.Println("With generics (one function, any numeric type):")
	fmt.Println("  SumNumbers(ints)   :", SumNumbers(ints))
	fmt.Println("  SumNumbers(floats) :", SumNumbers(floats))
}
