package main

import "fmt"
import "time"

func main() {
	i := 2
	fmt.Println("write", i, " as ")

	switch i {
	case 1:
		fmt.Println("One")
	case 2:
		fmt.Println("Two")
	case 3:
		fmt.Println("Three")
	}


	t := time.Now()
	switch t.Weekday() {
		case time.Friday, time.Saturday:
			fmt.Println("it's the weekend")
		default:
			fmt.Println("it's a weekday")
	}
}
