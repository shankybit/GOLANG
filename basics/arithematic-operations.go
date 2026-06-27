package main

import (
	"fmt"
	"math"
)

func main() {
	var a, b int = 10, 3
	var result int

	result = a + b
	fmt.Println(result)

	result = a - b
	fmt.Println(result)

	result = a * b
	fmt.Println(result)

	result = a / b
	fmt.Println(result)

	result = a % b
	fmt.Println(result)

	const p float64 = 22 / 7.0
	fmt.Println(p)

	var maxInt int64 = 5456686896754563879
	fmt.Println(maxInt)

	maxInt = maxInt + 1
	fmt.Println(maxInt)

	var smallFloat float64 = 1.0e-323
	fmt.Println(smallFloat)

	smallFloat = smallFloat / math.MaxFloat64
	fmt.Println(smallFloat)

}
