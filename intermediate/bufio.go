package main

import (
	"bufio"
	"fmt"
	"os"
)

// "bufio"
// "fmt"
// "strings"

func main() {

	// reader := bufio.NewReader(strings.NewReader("Hello bufio Package !!, This is \n a hell of a read "))

	// data := make([]byte, 20)
	// n, err := reader.Read(data)

	// if err != nil {
	// 	fmt.Println("Error Reading: ", err)
	// 	return
	// }

	// fmt.Printf("Read %d bytes %s \n", n, data[:n])

	// line, err := reader.ReadString('\n')

	// if err != nil {
	// 	fmt.Println("Error Reading string: ", err)
	// 	return
	// }

	// fmt.Println("Read string: ", line)

	writer := bufio.NewWriter(os.Stdout)

	//Writing byte slice
	data := []byte("Hello, bufio package !! \n")
	n, err := writer.Write(data)
	if err != nil {
		fmt.Println("Error waiting: ", err)
		return
	}
	fmt.Printf("Wrote %d bytes\n ", n)

	// Flush the buffer to ensure all data
	err = writer.Flush()
	if err != nil {
		fmt.Println("Error flushing writer: ", err)
		return
	}

	str := "This is a string. \n"
	n, err = writer.WriteString(str)
	if err != nil {
		fmt.Println("Error writing string: ", str)
		return
	}
	fmt.Printf("Wrote %d bytes, \n", n)

	err = writer.Flush()
	if err != nil {
		fmt.Println("Errot Flushing writer: ", err)
		return
	}

}
