package main

import (
	"encoding/xml"
	"fmt"
	"log"
)

type Person struct {
	XMLName xml.Name `xml:"person"`
	Name    string   `xml:"name"`
	Age     int      `xml:"age,omitempty"`
	// City    string   `xml:"city,omitempty"`
	Email   string  `xml:"email"`
	Address Address `xml:"address"`
}

type Address struct {
	City  string `xml:"city"`
	State string `xml:"state"`
}

func main() {

	// person := Person{Name: "John", Age: 30, City: "London", Email: "john@email.com"}
	person := Person{Name: "John", Email: "john@email.com", Address: Address{City: "Oakland", State: "CA"}}

	xmlData, err := xml.Marshal(person)
	if err != nil {
		log.Fatalln("Error Marshalling XML Data", err)
		return
	}
	fmt.Println("XML Data", string(xmlData))

	xmlData1, err := xml.MarshalIndent(person, "", " ")
	if err != nil {
		log.Fatalln("Error Marshalling XML Data", err)
		return
	}
	fmt.Println("XML Data", string(xmlData1))

	// xmlRaw := `<person><name>Jane</name><age>30</age></person>`
	xmlRaw := `<person><name>Jane</name><age>30</age><address><city>San Francisco</city><state>CA</state></address></person>`

	var personxml Person
	err = xml.Unmarshal([]byte(xmlRaw), &personxml)
	if err != nil {
		log.Fatalln("Error Unmarshalling data", err)
		return
	}
	fmt.Println("XML Data: ", personxml)
	fmt.Println("Local String", personxml.XMLName.Local)
	fmt.Println("Namespace", personxml.XMLName.Space)

	book := Book{
		ISBN:       "543-34-112-32-89",
		Title:      "Go Bootcamp",
		Author:     "Ashish",
		Pseudo:     "Pseudo",
		PseudoAttr: "Pseudo Attribute",
	}

	xmlDataAttr, err := xml.MarshalIndent(book, "", "  ")
	if err != nil {
		log.Fatalln("Error Marshalling XML Data: ", xmlDataAttr)
		return
	}
	fmt.Println("XML Data: ", string(xmlDataAttr))

}

type Book struct {
	XMLName    xml.Name `xml:"book"`
	ISBN       string   `xml:"isbn,attr"`
	Title      string   `xml:"title,attr"`
	Author     string   `xml:"author,attr"`
	Pseudo     string   `xml:"pseudo"`
	PseudoAttr string   `xml:"pseudoattr,attr"`
}
