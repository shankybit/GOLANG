package main

import (
	"fmt"
	"strconv"
)

func main() {

	numStr := "12345"
	num, err := strconv.Atoi(numStr)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(num % 10)

	numb, er := strconv.ParseInt(numStr, 10, 32)
	if er != nil {
		fmt.Println("Error parsing the whole value", er)
	}

	fmt.Println("Parsed Integer: ", numb+1)

	floatstr := "3.143"
	floatval, er := strconv.ParseFloat(floatstr, 64)
	if er != nil {
		fmt.Println("Error parsing value: ", er)
	}

	fmt.Printf("Parsed Float: %.3f\n", floatval+1.0)

	binaryStr := "1010010"
	bin, eer := strconv.ParseInt(binaryStr, 2, 64)
	if eer != nil {
		fmt.Println("Error: ", eer)
		return
	}

	fmt.Println("Binary number: ", bin)

	//hexadecimal
	hexStr := "2f34d"
	hex, eer := strconv.ParseInt(hexStr, 16, 64)
	if eer != nil {
		fmt.Println("Error: ", eer)
		return
	}

	fmt.Println("Binary number: ", hex)

	//trying Atoi with hexadecimal
	hexStrng := "2f34d"
	hexa, eer := strconv.Atoi(hexStrng)
	if eer != nil {
		fmt.Println("Error: Cannt parse ", eer)
		return
	}

	fmt.Println("Binary number: ", hexa)

}
