package main

import (
	"fmt"
	"sync"
)

type person struct {
	name string
	age  int
}

func main() {
	var pool = sync.Pool{
		// New: func() interface{} {
		// 	fmt.Println("Creating a new Person")
		// 	return &person{}
		// },
	}

	pool.Put(&person{name: "John", age: 81})
	//Get an object from the pool
	person1 := pool.Get().(*person)
	// person1.name = "John"
	// person1.age = 18
	// fmt.Println("Got person: ", person1)

	fmt.Printf("Person1 - Name: %s, Age: %d\n", person1.name, person1.age)

	pool.Put(person1)
	fmt.Println("Returned person to pool")

	person2 := pool.Get().(*person)
	fmt.Println("Got another person: ", person2)

	person3 := pool.Get()
	if person3 != nil {
		fmt.Println("Got person3: ", person3)
		person3.(*person).name = "Jane"
		pool.Put(person3)
	} else {
		fmt.Println("Sync pool is empty")
	}

	// Returning object to the pool again
	pool.Put(person2)
	fmt.Println("Returned Persons to pool")

	person4 := pool.Get().(*person)
	fmt.Println("Got person: ", person4)

	person5 := pool.Get().(*person)
	fmt.Println("Got person: ", person5)

}
