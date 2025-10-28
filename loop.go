package main

import "fmt"

func main() {

	// Foor loop
	for j := 7; j <= 9; j++ {
		fmt.Println(j)
	}

	// White loop
	i := 1
	for i  <= 7 {
		fmt.Println(i)
		i += i

		// Conditionally breakign loop
		if i == 5 {
			break
		}
	}
}
