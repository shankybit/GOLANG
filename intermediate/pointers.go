package main

import "fmt"

func main() {

	var ptr *int

	var a int = 10
	ptr = &a

	fmt.Println(a)
	fmt.Println(ptr)

	if ptr == nil {
		fmt.Println("Pointer is nil")
	}

	modifyValue(&a)
	fmt.Println(ptr)
	fmt.Println(a)

}

func modifyValue(ptr *int) {
	*ptr = *ptr / 2
}
