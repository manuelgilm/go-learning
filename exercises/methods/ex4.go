package main

import "fmt"

type Point struct {
	X int
}

func (p Point) Bump() {
	p.X = 99
}

func Ex4() {
	fmt.Println("Exercise 4: Value Receiver copies")
	var p Point = Point{1}
	p.Bump()
	fmt.Println(p.X)
	
}
