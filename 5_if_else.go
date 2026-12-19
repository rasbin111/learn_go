package main

import "fmt"

func main() {
	age := 93

	if age > 18 && age < 90 {
		fmt.Println("You can vote")
	} else if age >= 90 {
		fmt.Println("Thank you. You can vote")
	} else {
		fmt.Println("You can't vote")
	}
}
