package main

import (
	"fmt"
	"slices"
)

func main() {
	// var numbers []int
	// var numbers1 = []int{1, 2, 3}

	// numbers2 := []int{9, 8, 7}

	// slice := make([]int, 5)
	a := [5]int{1, 2, 3, 4, 5}

	slice1 := a[1:4]
	fmt.Println(slice1)

	slice1 = append(slice1, 6, 7)
	fmt.Println(slice1)

	sliceCopy := make([]int, len(slice1))
	copy(sliceCopy, slice1)
	fmt.Println("Slicecopy", sliceCopy)

	var nilSlice []int
	// var newsliceCopy []int

	for _, v := range sliceCopy {
		nilSlice = append(nilSlice, v)
		fmt.Println(nilSlice)
	}

	if slices.Equal(sliceCopy, nilSlice) {
		fmt.Println("sliceCopy is equal to newsliceCopy")
	}

	twoD := make([][]int, 3)
	for i := 0; i < 3; i++ {
		innerLen := i + 1
		twoD[i] = make([]int, innerLen)
		for j := 0; j < innerLen; j++ {
			twoD[i][j] = i + j
			fmt.Printf("Adding value %d in outer slice at index %d, and in inner slice index of %d\n", i+j, i, j)
		}
	}

	fmt.Println(twoD)
	var slice2 []int
	slice2 = slice1[2:4]
	fmt.Println(slice2)

	fmt.Println("The capacity of slice2 is ", cap(slice2))
	fmt.Println("The length of slice2 is", len(slice2))

}
