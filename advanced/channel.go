package main

import (
	"fmt"
	"time"
)

func main() {

	greeting := make(chan string)
	greetString := "Hello"

	// var receiver string

	go func() {
		greeting <- greetString
		greeting <- "World"
		for _, e := range "abcde" {
			greeting <- string(e)
		}
	}()

	// s := "Hello from the people"
	// go func() {
	// 	receiver := <-greeting
	// 	fmt.Println(receiver)
	// }()

	receiver := <-greeting
	fmt.Println(receiver)
	receiver = <-greeting
	fmt.Println(receiver)

	for range 5 {
		receiver = <-greeting
		fmt.Println(receiver)
	}
	time.Sleep(1 * time.Second)
	fmt.Println("End of program")

}
