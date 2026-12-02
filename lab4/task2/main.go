package main

import "fmt"

// averageAge вычисляет средний возраст людей в карте.
func averageAge(people map[string]int) float64 {
	if len(people) == 0 {
		return 0
	}

	sum := 0
	for _, age := range people {
		sum += age
	}
	return float64(sum) / float64(len(people))
}

// main выводит средний возраст людей.
func main() {
	ages := map[string]int{
		"Алексей": 25,
		"Мария":   30,
		"Иван":    22,
	}

	fmt.Println("Средний возраст:", averageAge(ages))
}
