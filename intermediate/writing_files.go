package main

import (
	"fmt"
	"os"
)

func main() {

	file, err := os.Create("output.txt")
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	defer file.Close()

	//write data to a file
	data := []byte("Hello World\n")
	_, err1 := file.Write(data)
	if err1 != nil {
		fmt.Println("Error writing to file", err1)
	}

	fmt.Println("Data has been written successfully")

	file, err = os.Create("writeString.txt")
	if err != nil {
		fmt.Println("Error creating a file", err)
		return
	}
	defer file.Close()

	_, err = file.WriteString("Hello Go \n")
	if err != nil {
		fmt.Println("Error writing to a file: ", err)
		return
	}

	fmt.Println("Writing to writeString.txt is complete")

}
