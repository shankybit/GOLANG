package main

import (
	"fmt"
	"sync"
)

var once sync.Once

func initialize() {
	fmt.Println("Calling this function with once.Do will be called once")

}

func main() {

	var wg sync.WaitGroup
	for i := range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fmt.Println("Goroutine #", i)
			once.Do(initialize)
			// initialize()
		}()
	}
	wg.Wait()
}
