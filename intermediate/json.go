package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type Person struct {
	FirstName    string  `json:"first_name"`
	Age          int     `json:"age,omitempty"`
	EmailAddress string  `json:"email,omitempty"`
	Address      Address `json:"address,omitempty"`
}

type Address struct {
	City  string `json:"city,omitempty"`
	State string `json:"state,omitempty"`
}

func main() {

	person := Person{FirstName: "John", EmailAddress: "john@email.com"}
	jsonData, err := json.Marshal(person)
	if err != nil {
		fmt.Println("Error marshalling to JSON ", err)
		return
	}
	fmt.Println(string(jsonData))

	person1 := Person{FirstName: "John", EmailAddress: "john@email.com", Address: Address{City: "New York", State: "NY"}}
	jsonData1, err := json.Marshal(person1)
	if err != nil {
		fmt.Println("Error marshalling to JSON", err)
		return
	}
	fmt.Println(string(jsonData1))

	jsonD := `{"full_name": "John Doe", "emp_id": "009", "age": 30, "address":  {"city": "San Jose", "state": "CA"}}`

	var employeeFromJson Employee
	err = json.Unmarshal([]byte(jsonD), &employeeFromJson)
	if err != nil {
		fmt.Println("Error unmarshalling JSON:", err)
		return
	}

	fmt.Println(employeeFromJson)
	fmt.Println("Jenny's Age increased by 5 years", employeeFromJson.Age+5)
	fmt.Println("Jenny's City ", employeeFromJson.Address.City)

	listOfCityState := []Address{
		{City: "New York", State: "NY"},
		{City: "San Jose", State: "CA"},
		{City: "Las Vegas", State: "NV"},
		{City: "Modesto", State: "CA"},
		{City: "Clearwater", State: "FL"},
	}

	fmt.Println(listOfCityState)
	jsonList, err := json.Marshal(listOfCityState)
	if err != nil {
		log.Fatalln("Error Marshalling to JSON: ", err)
		return
	}
	fmt.Println("JSON List: ", string(jsonList))

	jsonData2 := `{"name": "John","age": 30,"address": {"city": "New York", "state":"NY"}}`
	var data map[string]interface{}

	err = json.Unmarshal([]byte(jsonData2), &data)
	if err != nil {
		log.Fatalln("Error Unmarshaling JSON", err)
		return
	}
	fmt.Println("Decoded/Unmarshalled", data)
	fmt.Println("Decoded/Unmarshalled", data["address"])
	fmt.Println("Decoded/Unmarshalled", data["name"])

}

type Employee struct {
	FullName string  `json:"full_name"`
	EmpID    string  `json:"emp_id"`
	Age      int     `json:"age"`
	Address  Address `json:"address"`
}
