package main

import "fmt"

// generateFibonacci отправляет числа Фибоначчи в канал и закрывает его.
func generateFibonacci(n int, ch chan<- int) {
	a, b := 0, 1
	for i := 0; i < n; i++ {
		ch <- a
		a, b = b, a+b
	}
	close(ch)
}

// printNumbers читает и выводит числа из канала.
func printNumbers(ch <-chan int, done chan<- bool) {
	for v := range ch {
		fmt.Println("Получено:", v)
	}
	done <- true
}

// main организует передачу чисел Фибоначчи через канал.
func main() {
	ch := make(chan int)
	done := make(chan bool)

	go generateFibonacci(10, ch)
	go printNumbers(ch, done)

	<-done
	fmt.Println("Канал закрыт, чтение завершено")

	v, ok := <-ch
	fmt.Println("Чтение из закрытого канала:", v, ok)
}
