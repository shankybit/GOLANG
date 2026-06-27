package main

import "fmt"

func main() {

	// age := 25

	// if age >= 18 {
	// 	fmt.Println("You are an adult")
	// }

	// temperature := 28

	// if temperature >= 30 {
	// 	fmt.Println("it is warm outside")
	// } else {
	// 	fmt.Println("it is cool outside")
	// }

	// grade := 87

	// if grade >= 90 {
	// 	fmt.Println("Grade A")
	// } else if grade > 80 {
	// 	fmt.Println("Grade B")
	// } else if grade > 70 {
	// 	fmt.Println("Grade C")
	// } else {
	// 	fmt.Println("Grade D")
	// }

	num := 17
	if num%2 == 0 {
		if num%3 == 0 {
			fmt.Println("Divisible by 6")
		} else {
			fmt.Println("Number is divisible by 2")
		}
	} else if num%3 == 0 {
		fmt.Println("Number is divisible by 3")
	} else {
		fmt.Println("Number is neither divisible by 3 or 2 or 6")
	}

	if 11%2 == 0 || 4%2 == 0 {
		fmt.Println("Valid number")
	} else {
		fmt.Println("The either number is not divisible by 2")
	}

}
