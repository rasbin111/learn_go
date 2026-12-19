package main

import (
	"fmt"
)

func add(x, y int) int {
	return x + y
}

func swap(x int, y int) (int, int) {
	return y, x
}

func main() {

	result := add(10, 20)
	a, b := 10, 20

	fmt.Println("Result:", result)

	a, b = swap(a, b)

	fmt.Println("a:", a)
	fmt.Println("b:", b)

}
