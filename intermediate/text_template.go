package main

import (
	"bufio"
	"fmt"
	"html/template"
	"os"
	"strings"
)

func main() {

	// templ := template.New("example")

	// templ, err := templ.New("example").Parse("Welcome {{.name}} How are you doing ??")
	// if err != nil {
	// 	panic(err)
	// }

	// templ := template.Must(template.New("example").Parse("Welcome {{.name}} How are you doing ??"))

	// data := map[string]interface{}{
	// 	"name": "John",
	// }

	// err := templ.Execute(os.Stdout, data)
	// if err != nil {
	// 	panic(err)
	// }

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter your name: ")
	name, _ := reader.ReadString('\n')
	// if err != nil {
	// 	panic(err)
	// }
	name = strings.TrimSpace(name)

	templates := map[string]string{
		"welcome":      "Welcome, {{.name}}! We're glad you joined.",
		"notification": "{{.nm}}, you have a notification: {{.ntf}}",
		"error":        "Oops! An error occured: {{.em}}",
	}

	//Parse and store templates
	parsedTemplates := make(map[string]*template.Template)

	for name, templ := range templates {
		parsedTemplates[name] = template.Must(template.New(name).Parse(templ))
	}

	for {
		fmt.Println("\nMenu")
		fmt.Println("1. Join")
		fmt.Println("2. Get Notification")
		fmt.Println("3. Get Error")
		fmt.Println("4. Exit")
		fmt.Println("Choose an option: ")
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		var data map[string]interface{}
		var templ *template.Template

		switch choice {
		case "1":
			templ = parsedTemplates["welcome"]
			data = map[string]interface{}{"name": name}
		case "2":
			fmt.Println("Enter yur notification message")
			notification, _ := reader.ReadString('\n')
			notification = strings.TrimSpace(notification)
			templ = parsedTemplates["notification"]
			data = map[string]interface{}{"nm": name, "ntf": notification}
		case "3":
			fmt.Println("Enter your error message:")
			errorMessage, _ := reader.ReadString('\n')
			errorMessage = strings.TrimSpace(errorMessage)
			templ = parsedTemplates["error"]
			data = map[string]interface{}{"nm": name, "em": errorMessage}
		case "4":
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Invalid choice. Please select a valid option.")
			continue
		}
		//render and print the template to the console
		err := templ.Execute(os.Stdout, data)
		if err != nil {
			fmt.Println("Error executing the template")
		}
	}

}
