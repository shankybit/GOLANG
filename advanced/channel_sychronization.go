package main

import (
	"fmt"
	"time"
)

// func main() {

// 	done := make(chan bool)

// 	go func() {
// 		fmt.Println("Working...")
// 		time.Sleep(2 * time.Second)
// 		done <- false
// 	}()

// 	rec := <-done
// 	fmt.Println(rec)
// 	fmt.Println("Finished")

// }

// func main() {
// 	ch := make(chan int)

// 	go func() {
// 		ch <- 9
// 		fmt.Println("Sent value")
// 		time.Sleep(1 * time.Millisecond)
// 	}()
// 	value := <-ch
// 	fmt.Println(value)
// }

// ============SYNCHRONIZING MULTIPLE GOROUTINES
// func main() {
// 	numGoroutines := 3
// 	done := make(chan int, numGoroutines)

// 	for i := range numGoroutines {

// 		go func(id int) {
// 			fmt.Printf("Goroutines %d working...\n", id)
// 			time.Sleep(time.Second)
// 			done <- id
// 		}(i)
// 	}

// 	for range numGoroutines {
// 		rec := <-done // WAIT FOR ALL SIGNAL GOROUTINES
// 		fmt.Println(rec)
// 	}
// }

// =============SYNCHRONIZING DATA EXCHANGE
func main() {

	data := make(chan string, 5)
	go func() {
		for i := range 5 {
			data <- "hello " + string(rune('0'+i))
			time.Sleep(100 * time.Millisecond)
		}
		close(data)
	}()

	for value := range data {
		fmt.Println("Received value", value, ":", time.Now())
	}
}
