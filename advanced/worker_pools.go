package main

import (
	"fmt"
	"time"
)

type ticketRequest struct {
	personID   int
	numTickets int
	cost       int
}

// simulate processing of ticket requests
func ticketProcessor(requests <-chan ticketRequest, results chan<- int) {
	for req := range requests {
		fmt.Printf("Processing %d ticket(s) of personID %d with total cost %d\n ", req.numTickets, req.personID, req.cost)
		// simulate processing time
		time.Sleep(time.Second)
		results <- req.personID
	}
}

func main() {
	numRequests := 5
	price := 5
	ticketRequests := make(chan ticketRequest, numRequests)
	ticketResults := make(chan int)

	numOfWorkers := 3

	for range numOfWorkers {
		go ticketProcessor(ticketRequests, ticketResults)
	}

	for i := range numRequests {
		ticketRequests <- ticketRequest{personID: (i + 1), numTickets: (i + 1) * 2, cost: (i + 1) * price}
	}

	close(ticketRequests)

	for range numRequests {
		fmt.Printf("Ticket for personID %d processed successfully\n", <-ticketResults)
	}
}

// ================ BASIC WORKER POOL
// func worker(id int, tasks <-chan int, results chan<- int) {
// 	for task := range tasks {
// 		fmt.Printf("worker %d processing tasd %d\n", id, task)
// 		// Simulate work
// 		time.Sleep(time.Second)
// 		results <- task * 2
// 	}
// }

// func main() {

// 	numOfWorkers := 3
// 	numJobs := 10
// 	tasks := make(chan int, numJobs)
// 	results := make(chan int, numJobs)

// 	// Create workers
// 	for i := range numOfWorkers {
// 		go worker(i, tasks, results)
// 	}

// 	// Send values to the tasks channel
// 	for i := range numJobs {
// 		tasks <- i
// 	}

// 	close(tasks)

// 	for range numJobs {
// 		result := <-results
// 		fmt.Println(result)
// 	}

// }
