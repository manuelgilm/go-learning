package main

import "fmt"

type Counter int

type Point struct {
	X int
}

func (p Point) Bump() {
	p.X = 99
}
type Box struct {
	N int
}

func (b *Box) Add(x int) {
	b.N = b.N + x
}

func (c Counter) Value() int {
	return int(c)
}
func (c *Counter) Inc() {
	*c = *c + 1
}

func main() {
	ex1()
	ex2()
	ex3()
	ex4()
}
func ex4() {
	fmt.Println("Exercise 4")
	p := Point{1}
	p.Bump()
	fmt.Println(p.X)

}
func ex3() {
	fmt.Println("Exercise 3")
	var b Box = Box{2}
	b.Add(3)
	p := &b
	fmt.Println(b.N)
	p.Add(4)
	fmt.Println(p.N)
}
func ex1() {
	fmt.Println("Exercise 1")
	fmt.Println(Counter(5).Value())
}

func ex2() {
	fmt.Println("Exercise 2")
	var counter Counter
	counter.Inc()
	counter.Inc()
	fmt.Println(counter.Value())
}

