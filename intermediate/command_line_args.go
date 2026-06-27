package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {

	// fmt.Println("Command: ", os.Args[0])

	// fmt.Println("Command: ", os.Args[1])

	for i, arg := range os.Args {
		fmt.Println("Argument", i, ":", arg)
	}

	//Define flags
	var name string
	var age int
	var male bool

	flag.StringVar(&name, "name", "john", "Name of thhe user")
	flag.IntVar(&age, "age", 34, "Age of the user")
	flag.BoolVar(&male, "male", true, "Is user male")

	flag.Parse()

	fmt.Println("Name: ", name)
	fmt.Println("Age", age)
	fmt.Println("Male", male)

}
