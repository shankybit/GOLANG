package main

import (
	"fmt"
	"time"
)

func main() {

	ch := make(chan int)
	go func() {
		time.Sleep(3 * time.Second)
		receiver := <-ch
		fmt.Println(receiver)
		fmt.Println("3 second Goroutine finished")
	}()
	ch <- 1

	// go func() {
	// 	ch <- 1
	// time.Sleep(2 * time.Second)
	// fmt.Println("2 second goroutine finished")
	// }()

	// go func() {
	// 	// ch <- 1
	// 	time.Sleep(3 * time.Second)
	// 	fmt.Println("3 second goroutine finished")
	// }()
	// receiver := <-ch // if receiver doesn't has a value it blocks or the receiver doesn't exists
	// fmt.Println(receiver)
	fmt.Println("End of program")
}
