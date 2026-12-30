package main

import "fmt"

type Counter int

func (c Counter) Value() int {return int(c)}

func Ex1() {
	fmt.Println("Exercise 1: Value Receiver")
	c := Counter(5)
	fmt.Println(c.Value())
}
