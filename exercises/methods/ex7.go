package main

import "fmt"

type IntList []int

func (i IntList) Sum() int {
	var s int = 0
	for _, v := range(i) {
		s = s + v
	}
	return s
}

func Ex7() {
	fmt.Println("Exercise 7: Method on a named slice type")
	var il IntList = IntList{1,2,3}
	fmt.Println(il.Sum())
}
