package main

import (
	"errors"
	"fmt"
	"math"
)

func sqrt(x float64) (float64, error) {
	if x < 0 {
		return 0, errors.New("cannot find the square root for the negative number")
	}
	return math.Sqrt(x), nil

}

func processData(data []byte) error {
	if len(data) == 0 {
		return errors.New("No data to be processed")
	}
	return nil
}

func main() {
	val, err := sqrt(4)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(val)

	// data := []byte{2, 7, 8}

	// err1 := processData(data)
	// if err1 != nil {
	// 	fmt.Println("Error: ", err1)
	// 	return
	// }
	// fmt.Println("Data preprocessed successfully")
	// ----error interface of builtin package
	// err2 := eprocess()
	// if err2 != nil {
	// 	fmt.Println("Error: ", err2)
	// 	return
	// }
	// fmt.Println("Data preprocessed successfully")

	er := readConfig()
	if er != nil {
		fmt.Println(er)
		return
	}
	fmt.Println("Data read successfully !!")

}

type myError struct {
	message string
}

func (m *myError) Error() string {
	return fmt.Sprintf("Error: %s", m.message)
}

func eprocess() error {
	return &myError{"Custom error message"}
}

func readData() error {
	er := readConfig()
	if er != nil {
		return fmt.Errorf("readData: %w", er)
	}
	return nil
}

func readConfig() error {
	return errors.New("config error")
}
