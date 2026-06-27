package main

import "fmt"

func main() {

	//
	//Entering a valid input
	process(5)

	dog := Dog{}
	MakeItSpeak(dog)

	cat := Cat{}
	MakeItSpeak(cat)

	//Entering an invalid input
	process(-3)
}

func process(i int) {
	defer fmt.Println("Deferred 1")
	defer fmt.Println("Deferred 2")
	if i < 0 {
		defer fmt.Println("Before panic")
		fmt.Println("Input is: ", i)
		panic("Unable to process as the number is less than zero")
	}
	fmt.Println("Processing: ", i*2)
}

type Speaker interface {
	Speak() string
}

type Dog struct{}

type Cat struct{}

//struct can be passed directly in a method declared in Interface
func (d Dog) Speak() string {
	return "Woof!"
}

func (c Cat) Speak() string {
	return "Meow Meow Meow Meoowwww!!"
}

func MakeItSpeak(s Speaker) {
	fmt.Println(s.Speak())
}
