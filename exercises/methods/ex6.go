package main

import "fmt"

type Celsius float64

func (c Celsius) Fahrenheit() float64 {
	c = c*9/5+32
	return float64(c)
}

func Ex6() {
	fmt.Println("Exercise 6: Method on a named float type")
	var c Celsius = 100.00
	fmt.Printf("%0.1f \n",c.Fahrenheit())
	
}
