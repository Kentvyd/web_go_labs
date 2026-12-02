package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// factorial вычисляет факториал числа.
func factorial(n int, wg *sync.WaitGroup) {
	defer wg.Done()

	time.Sleep(300 * time.Millisecond)

	result := 1
	for i := 2; i <= n; i++ {
		result *= i
	}
	fmt.Printf("Факториал %d = %d\n", n, result)
}

// randomNumbers генерирует случайные числа.
func randomNumbers(count int, wg *sync.WaitGroup) {
	defer wg.Done()

	time.Sleep(100 * time.Millisecond)

	nums := make([]int, count)
	for i := range nums {
		nums[i] = rand.Intn(100) + 1
	}
	fmt.Println("Случайные числа:", nums)
}

// seriesSum вычисляет сумму числового ряда.
func seriesSum(n int, wg *sync.WaitGroup) {
	defer wg.Done()

	time.Sleep(200 * time.Millisecond)

	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
	}
	fmt.Printf("Сумма ряда 1..%d = %d\n", n, sum)
}

// main запускает три функции в горутинах.
func main() {
	start := time.Now()
	fmt.Println("Запуск трёх горутин...")

	var wg sync.WaitGroup
	wg.Add(3)

	go factorial(10, &wg)
	go randomNumbers(5, &wg)
	go seriesSum(100, &wg)

	wg.Wait()

	fmt.Println("Все функции завершили работу")
	fmt.Println("Общее время:", time.Since(start).Round(100*time.Millisecond))
}
