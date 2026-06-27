package main

import (
	"encoding/json"
	"net/http"
)

type Person struct {
	Name string `json:"name"`
	Age  int32  `json:"age"`
}

var personData = map[string]Person{
	"1": {Name: "John Doe", Age: 30},
	"2": {Name: "Jane Doe", Age: 20},
	"3": {Name: "Jack Doe", Age: 25},
}

func getPersonHandler(w http.ResponseWriter, r *http.Request) {
	// Get the ID from URL query parameters
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "ID is missing", http.StatusBadRequest)
		return
	}

	//Check if the ID exists in the personData map
	person, exists := personData[id]
	if !exists {
		http.Error(w, "Person not found", http.StatusNotFound)
		return
	}

	// Set the response header to application/json
	w.Header().Set("Content-Type", "application/json")

	// Encode the person data to JSONand write to the response
	if err := json.NewEncoder(w).Encode(person); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}

}

func main() {
	// Set up the endpoint and the handler function
	http.HandleFunc("/person", getPersonHandler)

	// Start the server
	http.ListenAndServe(":8000", nil)
}
