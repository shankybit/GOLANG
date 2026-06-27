package main

import (
	"errors"
	"fmt"
)

func main() {

	c, d := divide(5, 2)
	fmt.Printf("The integer value: %d and the float value: %f\n", c, d)

	j, k := compare(7, 7)
	fmt.Println(j, " ", k)
}

// func divide(a int, b int) (int, float64) {
// 	c := a / b
// 	d := float64(a) / float64(b)
// 	return c, d
// }

func divide(a int, b int) (c int, d float64) {
	c = a / b
	d = float64(a) / float64(b)
	return
}

func compare(a, b int) (string, error) {
	if a > b {
		return "a is greater than b", nil
	} else if a < b {
		return "b is greater than a", nil
	} else {
		return "", errors.New("Unable to compare")
	}
}
