package main

import "fmt"

var doubles = []int{0, 2, 4, 6, 8, 10}

func main() {
	for i, v := range doubles {
		fmt.Println("Double of", i, "is", v)
	}
}
