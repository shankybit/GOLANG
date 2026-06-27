package main

import "fmt"

func main() {

	ch := make(chan int)

	go func() {
		ch <- 1
		close(ch)
	}()

	for {
		select {
		case msg, ok := <-ch:
			if !ok {
				fmt.Println("Channel closed")
				return
			}
			fmt.Println("Received: ", msg)
		}
	}
}

// func main() {
// 	ch := make(chan int)

// 	go func() {
// 		time.Sleep(2 * time.Second)
// 		ch <- 1
// 		close(ch)
// 	}()

// 	select {
// 	case msg := <-ch:
// 		fmt.Println("Received: ", msg)
// 	case <-time.After(3 * time.Second):
// 		fmt.Println("Timeout")
// 		close(ch)
// 	}
// }

// func main() {

// 	ch1 := make(chan int)
// 	ch2 := make(chan int)

// 	go func() {
// 		time.Sleep(time.Second)
// 		ch1 <- 1
// 	}()

// 	go func() {
// 		time.Sleep(time.Second)
// 		ch2 <- 2
// 	}()

// 	time.Sleep(2 * time.Second)

// 	for range 2 {
// 		select {
// 		case msg1 := <-ch1:
// 			fmt.Println("Received from ch1 ", msg1)
// 		case msg2 := <-ch2:
// 			fmt.Println("Received from ch2 ", msg2)
// 		default:
// 			fmt.Println("No channel is ready..")
// 		}
// 	}
//  close(ch1)
//  close(ch2)

// }

// func main() {
// 	str := "helloo"

// 	runes := []rune(str)
// 	ch1 := make(chan rune, 2)
// 	ch2 := make(chan rune, 2)
// 	ch3 := make(chan rune, 2)

// 	var counter int = 0
// 	for i := range 2 {
// 		// fmt.Println("Index: ", string(runes[counter]))
// 		ch1 <- runes[counter]
// 		counter++
// 		// fmt.Println("Index: ", string(runes[counter]))
// 		ch2 <- runes[counter]
// 		counter++
// 		// fmt.Println("Index: ", string(runes[counter]))
// 		ch3 <- runes[counter]
// 		counter++
// 		fmt.Println(i)
// 	}

// 	for range 2 {
// 		fmt.Println(string(<-ch1))
// 		fmt.Println(string(<-ch2))
// 		fmt.Println(string(<-ch3))
// 	}
// 	fmt.Println(counter)
// }
