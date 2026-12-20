package main

import "fmt"

type Vertex struct {
	X int
	Y int
}

func main() {
	var v1 Vertex

	v1.X = 10
	v1.Y = 11

	fmt.Println("v1:", v1)

	var v2 Vertex = Vertex{X: 100, Y: 110}

	fmt.Println("v2:", v2)

	v3 := Vertex{X: 200, Y: 220}
	fmt.Println("v3:", v3)

	v4 := &Vertex{1, 2}
	v4.X = 20

	fmt.Println("v4:", v4)
	fmt.Printf("%T\n", v4)

}
