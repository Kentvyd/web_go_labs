package main

import "fmt"

// sum вычисляет сумму двух чисел.
func sum(x, y float64) float64 {
	return x + y
}

// diff вычисляет разность двух чисел.
func diff(x, y float64) float64 {
	return x - y
}

// main выводит сумму и разность двух чисел.
func main() {
	s := sum(7.5, 2.3)
	d := diff(7.5, 2.3)

	fmt.Println("Сумма:", s, "Разность:", d)
}


