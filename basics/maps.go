package main

import (
	"fmt"
	"maps"
)

func main() {

	var mapVariable = make(map[int]int)

	var array1 = []int{1, 2, 3, 4, 5, 6}
	for i, v := range array1 {
		mapVariable[i] = 2 * v
	}

	fmt.Println(mapVariable)
	delete(mapVariable, 2)
	fmt.Println(mapVariable)

	// clear(mapVariable)
	// fmt.Println(mapVariable)

	value, unknown := mapVariable[3]
	fmt.Println(value)
	fmt.Println(unknown)

	mapVariable2 := map[string]int{"a": 2, "b": 5}
	fmt.Println(mapVariable2)

	mapVariable3 := mapVariable

	if maps.Equal(mapVariable, mapVariable3) {
		fmt.Println("mapVariable and mapVariable3 are equal")
	} else {
		fmt.Println("mapVariable and mapVariable3 are not equal")
	}

	for k, v := range mapVariable3 {
		fmt.Printf("Key: %d, Value: %d\n", k, v)
	}

	var mapVariable4 map[string]string
	if mapVariable4 == nil {
		fmt.Println("This is a nil map")
	} else {
		fmt.Println("This is not a nil variable")
	}

	mapVariable4 = make(map[string]string)

	val := mapVariable4["hello"]
	fmt.Println(val)

	mapVariable4["hello"] = "world"
	fmt.Println(mapVariable4)

	fmt.Printf("The length of the map %d\n", len(mapVariable4))

	mapVariable5 := make(map[string]map[string]string)
	mapVariable5["key"] = mapVariable4

	fmt.Println(mapVariable5)

}
