package main

import (
	"fmt"
)

func main() {

	var i int = 10

	var p *int

	p = &i

	*p = 11

	fmt.Println("Value of p", *p)
	fmt.Println("Value of i", i)
}
