package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type Person struct {
	FirstName string `json:"first_name" db:"firstn" xml:"first_n"`
	LastName  string `json:"last_name,omitempty"`
	Age       int    `json:"-"`
}

func main() {

	// person := Person{FirstName: "Jane", LastName: "", Age: 0}
	person := Person{FirstName: "Jane", Age: 50}

	jsonData, err := json.Marshal(person)
	if err != nil {
		log.Fatalln("Error Marshalling struct: ", err)
		return
	}
	fmt.Println(string(jsonData))
}
