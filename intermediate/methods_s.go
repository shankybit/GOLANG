package main

import "fmt"

type Rectangle struct {
	length float64
	width  float64
}

type Circle struct {
	radius float64
}

func (r Rectangle) area() float64 {
	return r.length * r.width
}

func (c Circle) area() float64 {
	return 3.143 * c.radius * c.radius
}

func (r *Rectangle) Scale(n float64) {
	r.length *= n
	r.width *= n
}

type Shape struct {
	Rectangle
}

func main() {
	r := Rectangle{
		length: 8,
		width:  2,
	}

	c := Circle{
		radius: 5,
	}

	r.Scale(2.0)

	fmt.Println(r.area())
	fmt.Println(c.area())

	num1 := MyInt(3)
	num2 := MyInt(-5)

	fmt.Println(num1.isPositive())
	fmt.Println(num2.isPositive())
}

type MyInt int

func (m MyInt) isPositive() bool {
	return m > 0
}
