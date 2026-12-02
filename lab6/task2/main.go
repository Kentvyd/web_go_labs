package main

import "fmt"

func generateFibonacci(n int, ch chan<- int) {
	a, b := 0, 1
	for i := 0; i < n; i++ {
		ch <- a
		a, b = b, a+b
	}
	close(ch)
}

func printNumbers(ch <-chan int, done chan<- bool) {
	for v := range ch {
		fmt.Println("Получено:", v)
	}
	done <- true
}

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
