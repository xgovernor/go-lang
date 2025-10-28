package main

import "fmt"

func main() {
	a := [5]int{1,2,3,4,5}
	var b [2]int

	b[0]=50
	b[1]=5

	fmt.Println("Get: ", a[4])
	fmt.Println("Get: ", b)
	fmt.Println("Length is: ", len(b))


	// Matrix array
	matrix := [2][2]int{{1,2},{3,4}}

	for i := 0; i < len(matrix); i++ {
		for j := 0; j < len(matrix[i]); j++ {
			fmt.Println(matrix[i][j])
		}
	}
 }
