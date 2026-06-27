package main

import (
	"embed"
	_ "embed"
	"fmt"
	"io/fs"
	"log"
)

//go:embed example1.txt
var content string

//go:embed intermediate
var basicsFolder embed.FS

func main() {

	fmt.Println("Embedded content: ", content)

	// if err != nil {
	// 	fmt.Println("Cntent File: ", content)
	// }

	content1, err1 := basicsFolder.ReadFile("intermediate/example.txt")
	if err1 != nil {
		fmt.Println("Error Reading the file: ", err1)
	}

	fmt.Println("Content in the file: ", string(content1))

	err := fs.WalkDir(basicsFolder, "basics", func(path string, d fs.DirEntry, err error) error {

		if err != nil {
			fmt.Println(err)
			return err
		}
		fmt.Println(path)
		return nil
	})

	if err != nil {
		log.Fatal(err)
	}

}
