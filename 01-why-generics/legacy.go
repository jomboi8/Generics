package main

// SumInts adds all the values in m. All values must be int64.
func SumInts(m map[string]int64) int64 {
	var total int64
	for _, v := range m {
		total += v
	}
	return total
}

// SumFloats adds all the values in m. All values must be float64.
func SumFloats(m map[string]float64) float64 {
	var total float64
	for _, v := range m {
		total += v
	}
	return total
}
