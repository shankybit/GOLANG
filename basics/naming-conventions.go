package main

import "fmt"

type Employee struct {
	firstName string
	lastName  string
	age       int
}

func main() {

	const MAXRETRIES = 10
	var employeeID = 1001
	fmt.Println("Employee: ", employeeID)
}
