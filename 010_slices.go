package main

import "fmt"

func main() {
	primes := [6]int{2, 3, 5, 7, 11, 13}

	var s []int

	// s[0] = 30
	fmt.Printf("%T\n", s)
	fmt.Println(s)
	fmt.Println(primes)

	s2 := []int{1, 2, 3}
	s2 = append(s2, 4)

	fmt.Printf("Type of s2: %T\n", s2)
	fmt.Println(s2)

	s3 := primes[1:4]
	fmt.Println("s3: ", s3, len(s3), cap(s3))

	a := make([]int, 5, 10)

	fmt.Printf("len=%d, cap=%d, %v\n", len(a), cap(a), a)

	var b []int
	b = append(b, 10, 11, 12)
	fmt.Println("b:", b)
}
