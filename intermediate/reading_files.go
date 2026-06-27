package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {

	file, err := os.Open("output.txt")

	if err != nil {
		fmt.Println("Error opening file: ", err)
		return
	}

	defer func() {
		fmt.Println("Closing open file")
		file.Close()
	}()

	fmt.Println("File opened successfully")

	// Read the contents of the file
	// data := make([]byte, 1024)
	// _, err = file.Read(data)

	// if err != nil {
	// 	fmt.Println("Error reading data from file.", err)
	// 	return
	// }

	// fmt.Println("File content: ", string(data))

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		fmt.Printf("Line : %s \n", line)
	}

	err = scanner.Err()
	if err != nil {
		fmt.Println("Error reading file: ", err)
		return
	}

}
