package main

import "fmt"

func main() {
	var m map[string]int = make(map[string]int)

	m["Grade 1"] = 30
	m["Grade 2"] = 33
	m["Grade 3"] = 36

	for k, v := range m {
		fmt.Println(k, v)
	}

	fmt.Println(m)

	m2 := map[int]int{
		1: 10,
		2: 20,
	}

	elem, ok := m2[3]
	fmt.Println("Elem/ok:", elem, ok)

	delete(m2, 2)

	fmt.Println(m2)
}
