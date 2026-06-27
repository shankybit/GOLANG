package main

import (
	"fmt"
	"time"
)

func main() {

	ch := make(chan int)

	// for value := range ch {
	// 	fmt.Println("Received: ", value)
	// }

	go sendData(ch)

	receiveData(ch)

}

// Receive channel
func receiveData(ch <-chan int) {
	for value := range ch {
		time.Sleep(1 * time.Second)
		fmt.Println("Received: ", value)
	}
}

func sendData(ch chan<- int) {
	for i := range 5 {
		ch <- i
	}
	close(ch)
}
