package main

import "fmt"

func main() {
	process(10, 0)

}

func process(i int, counter int) int {
	defer fmt.Println("deferred value of i", i)
	defer fmt.Println("Another Deffered Statement execution")
	// defer fmt.Println("Second Deffered Statement execution")
	// defer fmt.Println("THird Deffered Statement execution")
	fmt.Println("Normal Statement execution")
	i++
	counter++
	if counter > 20 {
		return 0
	} else {
		return i * process(i, counter)
	}

}
