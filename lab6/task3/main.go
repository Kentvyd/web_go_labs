package main

import (
	"fmt"
	"math/rand"
	"time"
)

// generator генерирует числа и передаёт их через каналы.
func generator(count int, numbers chan<- int, toParity chan<- int) {
	for i := 0; i < count; i++ {
		n := rand.Intn(100)
		numbers <- n
		toParity <- n
		time.Sleep(100 * time.Millisecond)
	}
	close(numbers)
	close(toParity)
}

// parityChecker определяет чётность чисел.
func parityChecker(in <-chan int, messages chan<- string) {
	for n := range in {
		if n%2 == 0 {
			messages <- fmt.Sprintf("число %d чётное", n)
		} else {
			messages <- fmt.Sprintf("число %d нечётное", n)
		}
	}
	close(messages)
}

// main читает два канала с помощью select.
func main() {
	numbers := make(chan int)
	toParity := make(chan int)
	messages := make(chan string)

	go generator(5, numbers, toParity)
	go parityChecker(toParity, messages)

	for numbers != nil || messages != nil {
		select {
		case n, ok := <-numbers:
			if !ok {
				numbers = nil
				continue
			}
			fmt.Println("Сгенерировано:", n)
		case msg, ok := <-messages:
			if !ok {
				messages = nil
				continue
			}
			fmt.Println("Сообщение:", msg)
		}
	}

	fmt.Println("Оба канала закрыты, работа завершена")
}
