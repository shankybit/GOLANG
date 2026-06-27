package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {

	message := "Hello \ngo"
	message1 := "Hello \tgo"
	message2 := "Hello \rgo"
	rawMessage := `Hello \nGo`

	fmt.Println(message)
	fmt.Println(message1)
	fmt.Println(message2)
	fmt.Println(rawMessage)

	fmt.Println(len(message))
	fmt.Println(len(message1))
	fmt.Println(len(message2))
	fmt.Println(len(rawMessage))

	str1 := "Hello"
	str2 := "Alice"
	fmt.Println(str1 + " " + str2)

	str3 := "apple"
	str4 := "banana"
	str5 := "Apple"
	fmt.Println(str3 < str4)
	fmt.Println(str3 < str5)

	for i, ch := range message {
		fmt.Printf("\nThe index is %d and the value is %c: ", i, ch)
	}

	for _, ch := range message {
		fmt.Printf("\nthe value is %x: ", ch)
	}

	fmt.Println("\nRune count: ", utf8.RuneCountInString(message))

	greetingWithName := str1 + " " + str2
	fmt.Println(greetingWithName)

	var ch rune = 'a'
	fmt.Println(ch)

	var c rune = '本'
	fmt.Printf("\n%c\n", c)

	strn := "本"

	nstr := string(c)
	fmt.Println(nstr)

	fmt.Printf("Type of string %T", strn)

	r := '👍'
	fmt.Printf("%v\n", r)
	fmt.Printf("%c\n", r)

}
