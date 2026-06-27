package main

import "fmt"

func main() {

	var a int = 32
	b := int32(a)
	c := float64(b)
	fmt.Println(c)

	d := bool(true)
	fmt.Println(d)

	e := 3.14
	i := int32(e)
	fmt.Println(i)

	g := "Hello @ Japanese hello"
	var h []byte
	h = []byte(g)
	fmt.Println(h)
	k := []byte{255, 30, 70}
	fmt.Println(k)
	l := string(k)
	fmt.Println(l)

}
