package main

import "fmt"

func main() {

	sum := add(2, 3)
	fmt.Println(sum)

	greet := func() {
		fmt.Println("Hello Annymous Function")
	}

	greet()

	// operation := add
	// result := operation(2, 4)
	// fmt.Println(result)

	result := applyOperation(5, 3, add)
	fmt.Println("Result is: ", result)

	multiplyBy2 := createMultiplier(2)
	fmt.Println("Multiply by: ", multiplyBy2(6))

}

func add(a, b int) int {
	return a + b
}

func applyOperation(x int, y int, operation func(int, int) int) int {
	return operation(x, y)
}

func createMultiplier(factor int) func(int) int {
	return func(x int) int {
		return x * factor
	}
}
