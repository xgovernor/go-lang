package main

import "fmt"

func main() {
	names := make([]string, 3)

	names[0] = "Abu Taher Muhammad"
	names[1] = "Muhammad Abdul Halim"
	names[2] = "Adil M. Sunny"

	fmt.Println("emp: ", names)

	names = append(names, "Adil M. Sunny")

	for i := 0; i < len(names); i++ {
		fmt.Println(i, names[i])
	}

	names2 := make([]string, len(names))

	copy(names2, names)

	fmt.Println(names2)
	fmt.Println(names2[2:4])
}
