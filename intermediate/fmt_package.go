package main

import "fmt"

func main() {

	fmt.Print("Hello ")
	fmt.Print("World !")
	fmt.Print(1225)

	fmt.Println("Hello ")
	fmt.Println("World !")
	fmt.Println(1225)

	// name := "Johny"
	// age := 27

	// fmt.Printf("Name: %s, Age: %d\n", name, age)
	// fmt.Printf("Name: %s, Age: %b\n", name, age)
	// fmt.Printf("Name: %x, Age: %d\n", name, age)

	// s := fmt.Sprint("Hello", "World", 123, 456)
	// s1 := fmt.Sprintln("Hello", "World", 123, 456)
	// fmt.Println(s)
	// fmt.Println(s1)

	// sf := fmt.Sprintf("Name: %s, Age: %d", name, age)
	// fmt.Println(sf)

	var name string
	var age int

	fmt.Println("Enter your name and age: ")
	// fmt.Scanln(&name, &age)

	// fmt.Println("Enter your age: ")
	// fmt.Scan(&age)

	fmt.Scanf("%s\n%d", &name, &age)
	fmt.Printf("Name: %s\n", name)
	fmt.Printf("Age: %d\n", age)

	fmt.Println(checkAge(age))

	fmt.Println(checkOther(age))

}

func checkAge(age int) error {
	if age < 18 {
		return fmt.Errorf("THe age %d is too young to drive", age)
	}
	return nil
}

func checkOther(age int) string {
	if age >= 18 {
		return "Can drive"
	}
	return "\n"
}
