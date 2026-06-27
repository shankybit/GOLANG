package main

import (
	"fmt"
	"time"
)

// func main() {
// 	//*********************BLOCKING ON RECEIVE ONLY IF THE BUFFER IS EMPTY
// 	ch := make(chan int, 2)

// 	go func() {
// 		time.Sleep(2 * time.Second)
// 		ch <- 1
// 		ch <- 2
// 	}()
// 	fmt.Println("Value: ", <-ch)
// 	fmt.Println("Value: ", <-ch)
// 	fmt.Println("End of program")
// }

func main() {
	//*********************BLOCKING ON SEND ONLY IF THE BUFFER IS FULL

	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	// fmt.Println("Value: ", <-ch)
	// fmt.Println("Value: ", <-ch)
	go func() {
		time.Sleep(2 * time.Second)
		fmt.Println("Received ", <-ch) // if buffer length is met it skips the receiver as well
	}()
	fmt.Println("Blocking starts")
	ch <- 3
	fmt.Println("Blocking ends")
	fmt.Println("Received ", <-ch)
	fmt.Println("Received ", <-ch)

	fmt.Println("Buffered channels")
}
