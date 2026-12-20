package main

import (
	"fmt"
	"math"
)

type Vertex struct {
	X, Y float64
}

func (v Vertex) Abs() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

func (v *Vertex) Scale(f float64) {
	v.X = v.X * f
	v.Y = v.Y * f
}

type CFloat float64

func (f CFloat) Doubly() float64 {
	return float64(f) * 2.0
}

func main() {
	v := Vertex{2, 3}
	v.Scale(10)

	// fmt.Println(v.Abs())
	fmt.Println(v)

	c := CFloat(10)
	fmt.Println(c.Doubly())
}
