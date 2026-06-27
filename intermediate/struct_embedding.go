package main

import "fmt"

type person struct {
	name string
	age  int
}

type Employee struct {
	employeeInfo person
	// person
	empId  string
	salary float64
}

func (p person) introduce() {
	fmt.Printf("Hi I am %s and I am %d years old\n", p.name, p.age)
}

func (e Employee) introduce() {
	fmt.Printf("I am %s, I am %d years old and my salary is %.2f\n", e.employeeInfo.name, e.employeeInfo.age, e.salary)
}

func main() {

	emp := Employee{
		employeeInfo: person{name: "John", age: 33},
		empId:        "E001",
		salary:       50000.00,
	}

	fmt.Println(emp.employeeInfo.name)
	fmt.Println(emp.employeeInfo.age)
	fmt.Println(emp.empId)
	fmt.Println(emp.salary + 0.1*emp.salary)

	p := person{
		name: "Johny",
		age:  32,
	}

	p.introduce()
	emp.introduce()
}
