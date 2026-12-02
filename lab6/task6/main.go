package main

import (
	"bufio"
	"fmt"
	"os"
	"sync"
)

type job struct {
	index int
	text  string
}

type result struct {
	index    int
	original string
	reversed string
}

// reverse переворачивает строку с учётом Unicode.
func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// worker обрабатывает задачи из канала.
func worker(jobs <-chan job, results chan<- result, wg *sync.WaitGroup) {
	defer wg.Done()

	for j := range jobs {
		results <- result{index: j.index, original: j.text, reversed: reverse(j.text)}
	}
}

// readLines читает строки из файла.
func readLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

// main запускает пул воркеров для обработки строк файла.
func main() {
	path := "task6/input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	lines, err := readLines(path)
	if err != nil {
		fmt.Println("Не удалось прочитать файл:", err)
		return
	}

	var workers int
	fmt.Print("Количество воркеров: ")
	fmt.Scan(&workers)
	if workers < 1 {
		workers = 1
	}

	jobs := make(chan job)
	results := make(chan result)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go worker(jobs, results, &wg)
	}

	go func() {
		for i, line := range lines {
			jobs <- job{index: i, text: line}
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	ordered := make([]result, len(lines))
	for r := range results {
		ordered[r.index] = r
	}

	for _, r := range ordered {
		fmt.Printf("%d: %s -> %s\n", r.index+1, r.original, r.reversed)
	}
}
