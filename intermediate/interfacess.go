package main

import (
	"fmt"
	"math"
)

type geometry interface {
	area() float64
	perim() float64
}

type rect struct {
	length float64
	width  float64
}

type circle struct {
	radius float64
}

func (r rect) area() float64 {
	return r.length * r.width
}

func (c circle) area() float64 {
	return 3.143 * c.radius * c.radius
}

func (r rect) perim() float64 {
	return 2 * (r.length + r.width)
}

func (c circle) perim() float64 {
	return 2 * math.Pi * c.radius
}

func measure(g geometry) {
	fmt.Println(g)
	fmt.Println(g.perim())
	fmt.Println(g.area())
}

func main() {

	r := rect{
		length: 4.0,
		width:  2.0,
	}

	c := circle{
		radius: 3.0,
	}

	measure(r)
	measure(c)

	// fmt.Println(c.perim())
	// fmt.Println(r.perim())
	myPrinter(2, "hello", 776.34, true)
	printType(7)

}

func printType(i interface{}) {
	switch i.(type) {
	case int:
		fmt.Println("Type integer")
	case string:
		fmt.Println("Type string")
	case float32:
		fmt.Println("Type float")
	case bool:
		fmt.Println("Type boolean")
	default:
		fmt.Println("Type: Unknown")
	}

}

func myPrinter(i ...interface{}) {
	for _, v := range i {
		fmt.Println(v)
	}
}
