package main

import "fmt"

type Person struct {
	name string
	age  int
}

// PrintInfo выводит сведения о человеке.
func (p Person) PrintInfo() {
	fmt.Println("Имя:", p.name, "| Возраст:", p.age)
}

// main демонстрирует вывод сведений о человеке.
func main() {
	p := Person{name: "Иван", age: 20}
	p.PrintInfo()
}
