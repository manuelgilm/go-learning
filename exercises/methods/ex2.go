package main 

import "fmt"

func (c *Counter) Inc () {
	*c = *c +1
}

func Ex2() {
	fmt.Println("Exercise 2: Pointer Receiver")
	var c Counter
	c.Inc()
	c.Inc()
	fmt.Println(c)
}
