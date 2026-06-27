package main

import (
	"fmt"
	"math/rand"
)

func main() {

	// val := rand.New(rand.NewSource(time.Now().Unix()))

	// fmt.Println(val.Intn(100))

	for {
		fmt.Println("\nWelcome to the Dice's Game")
		fmt.Println("1. Roll the Dice")
		fmt.Println("2. Exit")
		fmt.Print("Enter your choice (1 or 2)\n")

		var choice int
		_, err := fmt.Scan(&choice)
		if err != nil || (choice != 1 && choice != 2) {
			fmt.Println("Invalid choice , please enter 1 or 2.")
			continue
		}
		if choice == 2 {
			fmt.Println("Thanks for playing! Goodbye.")
			break
		}

		die1 := rand.Intn(6) + 1
		die2 := rand.Intn(6) + 1

		// if choice == 1 {
		// 	op := rand.Intn(6) + 1
		// 	fmt.Println(op)
		// }

		fmt.Printf("You rolled a %d and a %d\n", die1, die2)

		fmt.Println("Do you want to roll again? (y/n): ")
		var rollAgain string

		_, err = fmt.Scan(&rollAgain)
		if err != nil || (rollAgain != "y" && rollAgain != "n") {
			fmt.Println("Invalid Input, assuming number")
			break
		}

		if rollAgain == "n" {
			fmt.Println("Thanks for palying ! Goodbye")
			break
		}
	}

}
