package main

import "fmt"

// func swap[T any](a T, b T) (T, T) {
// 	return b, a
// }

type Stack[T any] struct {
	elements []T
}

func (s *Stack[T]) push(element T) {
	s.elements = append(s.elements, element)
}

func (s *Stack[T]) pop() (T, bool) {
	if len(s.elements) == 0 {
		var zero T
		return zero, false
	}
	element := s.elements[len(s.elements)-1]
	s.elements = s.elements[:len(s.elements)-1]
	return element, true
}

func (s *Stack[T]) isEmpty() bool {
	return len(s.elements) == 0
}

func main() {

	// x, y := 1, 2
	// x, y = swap(x, y)

	// x1 := "John"
	// x2 := "Johny"

	// fmt.Println(x)
	// fmt.Println(y)

	// x1, x2 = swap(x1, x2)

	// fmt.Println(x1)
	// fmt.Println(x2)

	intStack := Stack[int]{}

	intStack.push(2)
	intStack.push(5)
	intStack.push(12)

	// for _, v := range s.elements {
	// 	fmt.Println(v)
	// }
	intStack.printAll()

	fmt.Println(intStack.pop())
	fmt.Println(intStack.pop())
	fmt.Println(intStack.isEmpty())

	// for _, v := range s.elements {
	// 	fmt.Println(v)
	// }
	intStack.printAll()
	intStack.pop()
	intStack.printAll()

	stringStack := Stack[string]{}

	stringStack.push("one")
	stringStack.push("two")
	stringStack.push("three")

	// for _, v := range s.elements {
	// 	fmt.Println(v)
	// }
	stringStack.printAll()

	fmt.Println(stringStack.pop())
	fmt.Println(stringStack.pop())
	fmt.Println(stringStack.isEmpty())

	// for _, v := range s.elements {
	// 	fmt.Println(v)
	// }
	stringStack.printAll()
	stringStack.pop()
	stringStack.printAll()

}

func (s Stack[T]) printAll() {
	if len(s.elements) == 0 {
		fmt.Println("The stack is empty")
		return
	}

	fmt.Println("Stack elements: ")
	for _, v := range s.elements {
		fmt.Println(v)
	}
}
