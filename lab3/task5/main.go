package main

import "fmt"

// main демонстрирует добавление и удаление элементов среза.
func main() {
	arr := [5]int{10, 20, 30, 40, 50}

	s := arr[:]
	fmt.Println("Исходный срез:", s)

	s = append(s, 60)
	fmt.Println("После добавления 60:", s)

	index := 2
	s = append(s[:index], s[index+1:]...)
	fmt.Println("После удаления элемента с индексом", index, ":", s)
}
