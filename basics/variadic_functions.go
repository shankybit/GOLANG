package main

import "fmt"

func main() {

	// var str = "Sum is: "

	srt, result := sum(1, 20, 40, 60, 120, 1120, 1320)
	fmt.Println(srt, result)

	szrt, res := sum(2, 202, 404, 605, 1201, 11203, 13202)
	fmt.Println(szrt, res)

	nums := []int{1, 2, 3, 4, 5, 6, 7, 8}
	seq, rest := sum(1, nums...)
	fmt.Println(seq, rest)

}

func sum(seq int, nums ...int) (int, int) {
	total := 0
	for _, v := range nums {
		total += v
	}

	return seq, total
}
