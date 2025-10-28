package main

import "fmt"

func main() {
	// String concatanation
	fmt.Println("go" + "lang")

	// Numbers
	fmt.Println("1+1=", 1+1)
	fmt.Println("7.0/3.0", 7.0/3.0)
	// Note:
	// Go supports `float32`, `float64`, `complex64`, `complex128` numbers

	// Boolean
	fmt.Println(true && false)
	fmt.Println(true || false)
	fmt.Println(!true)
}
