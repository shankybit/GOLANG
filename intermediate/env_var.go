package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {

	user := os.Getenv("JAVA_HOME")
	home := os.Getenv("GOPATH")

	fmt.Println("User env var: ", user)
	fmt.Println("Home env var: ", home)

	err := os.Setenv("FRUIT", "APPLE")
	if err != nil {
		fmt.Println(err)
	}

	for _, e := range os.Environ() {
		kvpair := strings.SplitN(e, "=", 2)
		fmt.Println(kvpair[0])
	}

	err = os.Unsetenv("FRUIT")
	if err != nil {
		fmt.Println("Error unsetting the environment variable: ", err)
	}
	fmt.Println("Fruit env: ", os.Getenv("FRUIT"))

	str := "a=b=c=d=e"
	fmt.Println(strings.SplitN(str, "=", -1))
	fmt.Println(strings.SplitN(str, "=", 0))
	fmt.Println(strings.SplitN(str, "=", 1))
	fmt.Println(strings.SplitN(str, "=", 2))
	fmt.Println(strings.SplitN(str, "=", 3))
	fmt.Println(strings.SplitN(str, "=", 4))
}
