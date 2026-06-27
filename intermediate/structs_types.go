package main

import "fmt"

type Person struct {
	firstName string
	lastName  string
	age       int
	address   Address
	PhoneHomeCell
}

type PhoneHomeCell struct {
	home string
	cell string
}

type Address struct {
	city    string
	country string
}

func main() {

	p := Person{
		firstName: "John",
		lastName:  "Doe",
		age:       32,
		address: Address{
			city:    "London",
			country: "U.K.",
		},
		PhoneHomeCell: PhoneHomeCell{
			home: "5464777867",
			cell: "6532788767",
		},
	}

	p2 := Person{
		firstName: "Jane",
		lastName:  "Foster",
	}

	p3 := Person{
		firstName: "Jane",
		lastName:  "Foster",
		age:       32,
		address: Address{
			city:    "Bellfast",
			country: "U.K.",
		},
		PhoneHomeCell: PhoneHomeCell{
			home: "5464777867",
			cell: "6532788767",
		},
	}

	str := p.firstName + " " + p.lastName

	fmt.Printf("My name is %s and age is %d\n", str, p.age)
	fmt.Scanf("%s\n%d", &p.firstName, &p.age)

	fmt.Printf("\nThe name is %s and age is %d", p.firstName+" "+p.lastName, p.age)

	fmt.Println(p2.address.city)
	fmt.Println(p2.address.country)

	p2.address.city = "New York"
	p2.address.country = "USA"

	user := struct {
		username string
		email    string
	}{
		username: "user123",
		email:    "pseudoemail@example.org",
	}

	fmt.Println("\n", user.username)
	fmt.Println("\n", p.age)

	fmt.Println("\n", p.fullName())

	p.incrementAgeByOne()

	fmt.Println("\n", p.age)
	fmt.Println(p2.address.city)
	fmt.Println(p2.address.country)
	fmt.Println(p.cell)

	fmt.Println(p == p2)
	fmt.Println(p == p3)

}

func (p Person) fullName() string {
	return p.firstName + " " + p.lastName
}

func (p *Person) incrementAgeByOne() {
	p.age++
}
