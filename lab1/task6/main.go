package main

import "fmt"

// average вычисляет среднее трёх чисел.
func average(a, b, c float64) float64 {
	return (a + b + c) / 3
}

// main выводит среднее значение трёх чисел.
func main() {
	fmt.Println("cреднее:", average(4, 8, 15))
}
