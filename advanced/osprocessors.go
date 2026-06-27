package main

import (
	"fmt"
	"os/exec"
)

func main() {

	cmd := exec.Command("ls", "-l")
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	fmt.Println("Output: ", string(output))

	// pr, pw := io.Pipe()

	// cmd := exec.Command("grep", "foo")
	// cmd.Stdin = pr

	// go func() {
	// 	defer pw.Close()
	// 	pw.Write([]byte("food is good\nbar\nbaz\n"))
	// }()

	// output, err := cmd.Output()
	// if err != nil {
	// 	fmt.Println("Error: ", err)
	// 	return
	// }

	// fmt.Println("Output: ", string(output))

	// cmd := exec.Command("printenv", "SHELL")
	// output, err := cmd.Output()
	// if err != nil {
	// 	fmt.Println("Error: ", err)
	// 	return
	// }
	// fmt.Println("Output: ", string(output))

	// cmd := exec.Command("sleep", "S")

	// err := cmd.Start()
	// if err != nil {
	// 	fmt.Println("Error: ", err)
	// 	return
	// }

	// time.Sleep(2 * time.Second)
	// err = cmd.Process.Kill()
	// if err != nil {
	// 	fmt.Println("Error killing process: ", err)
	// 	return
	// }

	// fmt.Println("Process killed")
	//Waiting
	// cmd.Wait()
	// if err != nil {
	// 	fmt.Println("Error waiting: ", err)
	// 	return
	// }

	// fmt.Println("Process is complete")
	// cmd := exec.Command("grep", "foo")
	// cmd.Stdin = strings.NewReader("food is good \nbar\nbaz\n")

	// output, err := cmd.Output()
	// if err != nil {
	// 	fmt.Println("Error: ", err)
	// 	return
	// }
	// fmt.Println("Output: ", string(output))

	// cmd := exec.Command("echo", "hello world")
	// output, err := cmd.Output()

	// if err != nil {
	// 	fmt.Println("error: ", err)
	// 	return
	// }

	// fmt.Println("Output: ", string(output))

}
