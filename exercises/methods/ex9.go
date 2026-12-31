package main

import "fmt"

type Point2 struct {
	X, Y int
}

func (p Point2) String() string {
	return fmt.Sprintf("(%v, %v)",p.X, p.Y)
}
func Ex9() {
	fmt.Println("Exercise 9: Implementing String() for fmt")
	var p Point2 = Point2{1,2}
	fmt.Println(p.String())
}
