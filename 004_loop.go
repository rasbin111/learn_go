package main

import "fmt"

func main() {
	i := 0
	for i < 10 {
		fmt.Println(i)
		i++
	}

	for {
		fmt.Println(i)

		if i == 15 {
			break
		}
		i++
	}

}
