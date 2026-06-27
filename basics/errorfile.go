package main

import (
	"errors"
	"fmt"
)

func main() {

	result, err := dividenumb(4, 2)
	if err != nil {
		fmt.Println("Error: ", err)
	}
	fmt.Println(result)

	repl, erro := dividenumb(10, 0)
	if erro != nil {
		fmt.Println("Error: ", erro)
	}
	fmt.Println(repl)

}

func dividenumb(i int, j int) (int, error) {
	if j == 0 {
		return 1, errors.New("Unable to divide")
	} else {
		return i / j, nil
	}
}
