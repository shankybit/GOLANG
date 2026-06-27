package main

import (
	"errors"
	"fmt"
)

func main() {

	err := doSomething()
	if err != nil {
		fmt.Print(err)
		return
	}
	fmt.Println("Operation completed successfully")
}

type customError struct {
	code    int
	message string
	err     error
}

func (e *customError) Error() string {
	return fmt.Sprintf("Error %d: %s", e.code, e.message)
}

func doSomething() error {
	// return &customError{
	// 	code:    500,
	// 	message: "Something went wrong !",
	// }
	err := doSomethingElse()
	if err != nil {
		return &customError{
			code:    500,
			message: "Something went wrong",
			err:     err,
		}
	}
	return nil
}

func doSomethingElse() error {
	return errors.New("internal error")
}
