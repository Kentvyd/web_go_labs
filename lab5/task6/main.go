package main

import "fmt"

type Stringer interface {
	String() string
}

type Book struct {
	title  string
	author string
	year   int
}

// String возвращает строковое представление книги.
func (b Book) String() string {
	return fmt.Sprintf("«%s» — %s, %d г.", b.title, b.author, b.year)
}

// main демонстрирует строковое представление книги.
func main() {
	b := Book{title: "Война и мир", author: "Лев Толстой", year: 1869}

	var s Stringer = b
	fmt.Println(s.String())

	fmt.Println(b)
}
