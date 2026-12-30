package main 

import "fmt"

type Box struct {
	N int
}

func (b *Box) Add(x int) {
	b.N = b.N + x
}

func Ex3(){
	fmt.Println("Exercise 3: Automatic address and dereference")
	b:= Box{2}
	b.Add(3)
	fmt.Println(b.N)
	p := &b
	p.Add(4)
	fmt.Println(p.N)
}
