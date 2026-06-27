package main

import "fmt"

func main() {

	// adder()
	x := adder()
	fmt.Println(x())
	fmt.Println(x())

	subval := subtr()

	fmt.Println(subval(1))
	fmt.Println(subval(1))
	fmt.Println(subval(1))
	fmt.Println(subval(1))

}

func subtr() func(int) int {
	countdown := 99
	return func(x int) int {
		countdown -= x
		return countdown
	}
}

func adder() func() int {
	i := 0
	fmt.Println("previous value of i", i)
	return func() int {
		i++
		return i
	}
}
