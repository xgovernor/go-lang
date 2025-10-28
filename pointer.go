package main

import "fmt"

func main() {
	i := 1

	fmt.Println("Initial value of i:", i)

	// Create a pointer to the variable i
	p := &i

	// Modify the value of i using the pointer
	*p = 2

	fmt.Println("Modified value of i:", i)
}
