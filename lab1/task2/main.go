package main

import "fmt"

// main показывает значения переменных разных типов.
func main() {
	var age int = 20
	var price float64 = 73.59
	var name string = "Владимир"
	var isPrezident bool = true

	fmt.Println("int:", age)
	fmt.Println("float64:", price)
	fmt.Println("string:", name)
	fmt.Println("bool:", isPrezident)
}
