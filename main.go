package main

import "math"

//go:wasmexport add
func add(a, b float64) float64 {
	return a + b
}

//go:wasmexport subtract
func subtract(a, b float64) float64 {
	return a - b
}

//go:wasmexport multiply
func multiply(a, b float64) float64 {
	return a * b
}

//go:wasmexport divide
func divide(a, b float64) float64 {
	if b == 0 {
		return math.NaN()
	}
	return a / b
}

//go:wasmexport power
func power(base, exp float64) float64 {
	return math.Pow(base, exp)
}

//go:wasmexport sqrt
func sqrt(a float64) float64 {
	if a < 0 {
		return math.NaN()
	}
	return math.Sqrt(a)
}

func main() {}
