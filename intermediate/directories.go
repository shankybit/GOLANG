package main

import (
	"os"
)

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {

	// checkError(os.Mkdir("subdir1", 0755))

	// defer os.RemoveAll("subdir1")
	// os.WriteFile("subdir/file", []byte(""), 0755)
	// checkError(os.MkdirAll("subdir/parent/child", 0755))
	// checkError(os.MkdirAll("subdir/parent/child1", 0755))
	// checkError(os.MkdirAll("subdir/parent/child2", 0755))
	// checkError(os.MkdirAll("subdir/parent/child3", 0755))
	// os.WriteFile("subdir/parent/file", []byte(""), 0755)
	// os.WriteFile("subdir/parent/child/file", []byte(""), 0755)

	// result, err := os.ReadDir("subdir/parent")
	// checkError(err)

	// for _, entry := range result {
	// 	fmt.Println(entry.Name(), entry.IsDir(), entry.Type())
	// }

	// checkError(os.Chdir("subdir/parent/child"))
	// result, err = os.ReadDir(".")
	// checkError(err)

	// fmt.Println("Reading subdir/parent/child")
	// for _, entry := range result {
	// 	fmt.Println(entry)
	// }

	// checkError(os.Chdir("../../../subdir/parent/child"))
	// dir, err := os.Getwd()
	// checkError(err)
	// fmt.Println(dir)
	// // os.Chdir("../../../subdir/parent/child")
	// result, err = os.ReadDir(".")
	// checkError(err)

	// fmt.Println("Reading subdir/parent/child")
	// for _, entry := range result {
	// 	fmt.Println(entry)
	// }

	// checkError(os.Chdir("../../.."))
	// dir, err = os.Getwd()
	// checkError(err)
	// fmt.Println(dir)

	// pathfile := "subdir/parent/child"

	// filepath.WalkDir(pathfile, func(path string, d os.DirEntry, err error) error {
	// 	if err != nil {
	// 		fmt.Println("Error: ", err)
	// 		return err
	// 	}
	// 	fmt.Println(path)
	// 	return nil
	// })

	// checkError(err)

	checkError(os.Remove("subdir1"))

}
