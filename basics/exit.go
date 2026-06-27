package main

import (
	"fmt"
	"os"
)

func main() {

	defer fmt.Println("Deferred statement")
	fmt.Println("Starting the main function")

	//code will be executed
	os.Exit(1)

	//code won't be executed
	fmt.Println("End of main function")

}
