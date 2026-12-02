package main

import (
	"fmt"
	"sync"
)

func runCounter(useMutex bool) int {
	var counter int
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				if useMutex {
					mu.Lock()
				}
				counter++
				if useMutex {
					mu.Unlock()
				}
			}
		}()
	}

	wg.Wait()
	return counter
}

func main() {
	fmt.Println("Без мьютекса (ожидалось 100000):", runCounter(false))
	fmt.Println("С мьютексом  (ожидалось 100000):", runCounter(true))
}
