package main

import "fmt"

func main() {
	fruit := "pineapple"

	switch fruit {
	case "apple":
		fmt.Println("It is an apple")
	case "banana":
		fmt.Println("It is a banana")
	default:
		fmt.Println("Not a fruit")
	}

	day := "saturday"

	switch day {
	case "monday", "tuesday", "wednesday", "thursday", "friday":
		fmt.Println("It is a ")
	case "saturday":
		fmt.Println("It is a weekend")
		fallthrough
	default:
		fmt.Println("Sunday funday")
	}

	number := 10

	switch {
	case number < 10:
		fmt.Println("Number is less than 10")
	case number > 10 && number < 20:
		fmt.Println("Number is between 10 and 20")
	default:
		fmt.Println("Number is equal to 10 or equal to or more than 20")
	}

	checkType(10)
	checkType(3.14)
	checkType("worldwa")
	checkType(true)
}

func checkType(x interface{}) {
	switch x.(type) {
	case int:
		fmt.Println("It's a integer")
	case float64:
		fmt.Println("It's a float")
	case string:
		fmt.Println("It's a string")
	default:
		fmt.Println("Unknown type")
	}
}
