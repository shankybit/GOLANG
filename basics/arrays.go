package main

import "fmt"

func main() {

	var numbs [5]int
	fmt.Println(numbs)

	numbs[3] = 33
	fmt.Println(numbs)

	numbs[2] = 20
	fmt.Println(numbs)

	fruits := [4]string{"apple", "banana", "orange", "grapes"}
	fmt.Println(fruits[2])

	originalArray := [3]int{1, 2, 3}
	var copiedArray *[3]int
	copiedArray = &originalArray

	fmt.Println(copiedArray[1])

	for i := 0; i < len(originalArray); i++ {
		fmt.Println("Element at index: ", i, ":", originalArray[i])
	}

	for index, value := range originalArray {
		fmt.Printf("Index value: %d , Value: %d\n", index, value)
	}

	_, a := someFunc()
	fmt.Println(a)

	array1 := [3]int{1, 3, 4}
	array2 := [3]int{5, 7, 9}

	fmt.Println("Array1 is equal to array2: ", array1 == array2)

	var matrix [3][3]int = [3][3]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}

	fmt.Println(matrix)

}

func someFunc() (int, int) {
	return 1, 2
}
