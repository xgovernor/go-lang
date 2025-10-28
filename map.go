package main

import "fmt"

func main() {
	m := make(map[string]int)

	m["k"] = 7
	m["k2"] = 13
	fmt.Println("map: ", m)

	v1, pres := m["k"]
	fmt.Println("v1: ", v1)
	fmt.Println("Press: ", pres)
}
