package main

import (
	"fmt"
	"unicode/utf8"
)

// stringLength возвращает длину строки в байтах.
func stringLength(s string) int {
	return len(s)
}

// main сравнивает длину строки в байтах и символах.
func main() {
	str := "Привет, Go!"

	fmt.Println("Строка:", str)
	fmt.Println("Длина в байтах (len):", stringLength(str))
	fmt.Println("Длина в символах (utf8.RuneCountInString):", utf8.RuneCountInString(str))
}
