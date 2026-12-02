package main

import (
	"errors"
	"fmt"
	"sync"
)

type Request struct {
	a, b   float64
	op     string
	result chan Result
}

type Result struct {
	value float64
	err   error
}

type calcTask struct {
	a, b float64
	op   string
}

// calculate выполняет арифметическую операцию.
func calculate(req Request) {
	var res Result

	switch req.op {
	case "+":
		res.value = req.a + req.b
	case "-":
		res.value = req.a - req.b
	case "*":
		res.value = req.a * req.b
	case "/":
		if req.b == 0 {
			res.err = errors.New("деление на ноль")
		} else {
			res.value = req.a / req.b
		}
	default:
		res.err = fmt.Errorf("неизвестная операция %q", req.op)
	}

	req.result <- res
}

// server обрабатывает запросы калькулятора в горутинах.
func server(requests <-chan Request) {
	for req := range requests {
		go calculate(req)
	}
}

// main отправляет запросы многопоточному калькулятору.
func main() {
	requests := make(chan Request)
	go server(requests)

	tasks := []calcTask{
		{10, 5, "+"},
		{10, 5, "-"},
		{10, 5, "*"},
		{10, 5, "/"},
		{10, 0, "/"},
		{3, 4, "^"},
	}

	lines := make([]string, len(tasks))
	var wg sync.WaitGroup

	for i, t := range tasks {
		wg.Add(1)
		go func(i int, t calcTask) {
			defer wg.Done()

			reply := make(chan Result)
			requests <- Request{a: t.a, b: t.b, op: t.op, result: reply}
			res := <-reply

			if res.err != nil {
				lines[i] = fmt.Sprintf("%g %s %g: ошибка: %v", t.a, t.op, t.b, res.err)
			} else {
				lines[i] = fmt.Sprintf("%g %s %g = %g", t.a, t.op, t.b, res.value)
			}
		}(i, t)
	}

	wg.Wait()
	close(requests)

	for _, line := range lines {
		fmt.Println(line)
	}
}
