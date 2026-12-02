package main

import "fmt"

// average вычисляет среднее двух целых чисел.
func average(a, b int) float64 {
	return float64(a+b) / 2
}

// main выводит среднее двух целых чисел.
func main() {
	fmt.Println("Среднее:", average(7, 4))
}
