package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
}

type Rectangle struct {
	width  float64
	height float64
}

// Area вычисляет площадь фигуры.
func (r Rectangle) Area() float64 {
	return r.width * r.height
}

type Circle struct {
	radius float64
}

// Area вычисляет площадь фигуры.
func (c Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
}

// main демонстрирует реализацию интерфейса Shape.
func main() {
	var s Shape

	s = Rectangle{width: 4, height: 6}
	fmt.Printf("Площадь прямоугольника: %.2f\n", s.Area())

	s = Circle{radius: 5}
	fmt.Printf("Площадь круга: %.2f\n", s.Area())
}
