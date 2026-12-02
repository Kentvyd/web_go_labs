package main

import (
	"fmt"
	"time"
)

// main выводит текущие дату и время.
func main() {
	now := time.Now()
	fmt.Println("Текущая дата и время:", now.Format("02.01.2006 15:04:05"))

}
