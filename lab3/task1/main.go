package main

import (
	"fmt"

	"lab3/mathutils"
)

// main демонстрирует вычисление факториала.
func main() {
	n := 5
	fmt.Println("Факториал числа", n, "=", mathutils.Factorial(n))
}
