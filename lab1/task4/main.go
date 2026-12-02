package main

import "fmt"

// main выводит результаты арифметических операций.
func main() {
	var a, b int = 15, 4

	fmt.Println("сумма:", a+b)
	fmt.Println("разность:", a-b)
	fmt.Println("произведение:", a*b)
	fmt.Println("частное:", a/b)
	fmt.Println("остаток:", a%b)
}
