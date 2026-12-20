package main

import (
	"fmt"
)

func main() {
	defer fmt.Println("Finishing the program I")
	defer fmt.Println("Finishing the program II")
	rank := 4

	switch rank {
	case 1:
		fmt.Println("You are the best")
	case 2:
		fmt.Println("You are second best")
	default:
		fmt.Println("You are going in the right direction")
	}

	age := 67
	var ageGroup string

	switch {
	case age < 13:
		ageGroup = "Tennage"
	case age > 19 && age < 60:
		ageGroup = "Adult"
	case age > 60:
		ageGroup = "Old"
	}
	fmt.Println("You are", ageGroup)

}
