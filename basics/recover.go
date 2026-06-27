package main

import "fmt"

func main() {

	process(5)

	for i := 0; i < 5; i++ {
		fmt.Println("-------------------------")
	}

	process(-3)

}

func process(i int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered: ", r)
		}
	}()
	if i < 0 {
		fmt.Println("Before panic")
		panic("Invalid input")
	}
	fmt.Println("The value is: ", i)
}
