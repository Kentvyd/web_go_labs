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

// Birthday увеличивает возраст на один год.
func (p *Person) Birthday() {
	p.age++
}

// main демонстрирует увеличение возраста.
func main() {
	p := Person{name: "Иван", age: 20}

	fmt.Println("До дня рождения:")
	p.PrintInfo()

	p.Birthday()

	fmt.Println("После дня рождения:")
	p.PrintInfo()
}
