package main

import (
	"encoding/base64"
	"fmt"
)

func main() {

	data := []byte("Hello Base 64 Encoding !")

	encoded := base64.StdEncoding.EncodeToString(data)
	fmt.Println(encoded)

	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		fmt.Println("Error in decoding")
		return
	}
	fmt.Println("Decoded: ", string(decoded))

	urlSafeEncoding := base64.URLEncoding.EncodeToString(data)
	fmt.Println("URL Safe Encoding", urlSafeEncoding)
}
