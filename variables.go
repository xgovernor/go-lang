package main

import "fmt"

func main() {
	// Variables
	var a string = "Initial"
	fmt.Println(a)

	// Defining multiple variable
	var b, c int = 1,2
	fmt.Println(b,c)

	// Dunamic veriable type inference
	var d = true
	fmt.Println(d)

	// Undefined value veriable
	var e int  // By default `0` will be assigned as value.
	fmt.Println(e)

	// Shorthand for defining value and type at once.
	f := "short"
	fmt.Println(f)

	// Constant variable
	const PI = 3.1415
	fmt.Println(PI)

}
