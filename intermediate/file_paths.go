package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

func main() {

	// relativePath := "./data/file.txt"
	// absolute := "/home/user/docs/file.txt"

	joinedPath := filepath.Join("C:/", "Users", "Admin", "Downloads", "number.txt")
	fmt.Println("Joined Path: ", joinedPath)

	normalizedPath := filepath.Clean("./Downloads/../Downloads/number.txt")
	fmt.Println("Normalized Path: ", normalizedPath)

	dir, file := filepath.Split("C:/Users/Admin/Downloads/number.txt")
	fmt.Println("File: ", file)
	fmt.Println("Path: ", dir)
	fmt.Println(filepath.Base("C:/Users/Admin/Downloads/number.txt"))

	fmt.Println(filepath.IsAbs(joinedPath))
	fmt.Println(filepath.IsAbs(normalizedPath))

	fmt.Println(filepath.Ext(file))
	fmt.Println(strings.TrimSuffix(file, filepath.Ext(file)))

	rel, err := filepath.Rel("a/b", "a/b/t/file")
	if err != nil {
		panic(err)
	}

	fmt.Println(rel)

	absPath, err := filepath.Abs(normalizedPath)
	if err != nil {
		fmt.Println("Error: ", err)
	} else {
		fmt.Println("Absolute Path: ", absPath)
	}

}
