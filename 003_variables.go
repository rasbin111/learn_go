package main

import (
	"fmt"
)

func main() {
	var i int
	var b float32
	var name string
	var status bool
	var sex rune = 'a'

	const pi = 3.1435

	var c, d int = 1, 2

	b = float32(c)

	i, e := 10, 20

	fmt.Println("i:", i)
	fmt.Println("b:", b)
	fmt.Println("name:", name)
	fmt.Println("s:", status)
	fmt.Println("c:", c)
	fmt.Println("d:", d)
	fmt.Println("e:", e)
	fmt.Printf("sex: %c\n", sex)
	fmt.Println("pi:", pi)
	fmt.Printf("Type of pi: %T\n", pi)
}
