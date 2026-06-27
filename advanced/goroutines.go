package main

import (
	"fmt"
	"time"
)

func main() {

	var err error

	fmt.Println("Beginning program")
	go sayHello()
	fmt.Println("After the function sayHello")

	go func() {
		err = doWork()
	}()
	go printLetter()

	go printNumbers()

	// err = doWork()
	if err != nil {
		fmt.Println("Error: ", err)
	} else {
		fmt.Println("Work completed successfully")
	}

	time.Sleep(2 * time.Second)

}

func sayHello() {
	fmt.Println("Hello from Goroutine")
	time.Sleep(1 * time.Second)
}

func printNumbers() {
	for i := range 5 {
		fmt.Println(i, time.Now())
		time.Sleep(10 * time.Millisecond)
	}
}

func printLetter() {
	for _, letter := range "abcde" {
		fmt.Println(string(letter), time.Now())
		time.Sleep(20 * time.Millisecond)
	}
}

func doWork() error {
	time.Sleep(1 * time.Second)
	return fmt.Errorf("an err occured in doWork")
}
