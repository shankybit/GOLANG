package main

import "fmt"

func main() {

	fmt.Println(factorial(9))
	fmt.Println(factorial(11))

	fmt.Println(sumOfDigits(2233445))

	fmt.Println(sumOfFibonacci(4))
}

func factorial(n int) int {
	if n == 0 {
		return 1
	}
	return n * factorial(n-1)
}

func sumOfDigits(n int) int {
	if n < 10 {
		return n
	}

	return n%10 + sumOfDigits(n/10)
}

func sumOfFibonacci(n int) int {
	if n == 0 || n == 1 {
		return 1
	}
	return sumOfFibonacci(n-1) + sumOfFibonacci(n-2)
}
