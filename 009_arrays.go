package main

import (
	"fmt"
)

func main() {
	var a [10]int

	a[0] = 10
	a[1] = 20

	fmt.Println(a)

	var names [2]string

	names[0] = "Ramkrishna"
	names[1] = "Sita"

	fmt.Println(names)

	primes := [6]int{2, 3, 5, 7, 11}

	fmt.Printf("%T\n", primes)
	fmt.Println(primes)
}
