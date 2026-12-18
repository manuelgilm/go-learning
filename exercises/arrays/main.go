package main 

import "fmt"

func main() {
	ex1()	
	ex2()
	ex3()
	ex4()
	ex5()
}

func ex1() {
	fmt.Println("Exercise 1: Zero-value array")
	var arr1 [5]int
	fmt.Println(arr1)
}

func ex2() {
	fmt.Println("Exercise 2: Explicit array literal")
	var arr1 [4]string = [...]string{"Go","arrays","are","fixed"}
	fmt.Println(arr1)
}

func ex3() {
	fmt.Println("Exercise 3:  Ellipsis array literal")
	var arr1 [4]int = [...]int{10,20,30,40}
	fmt.Println(arr1, len(arr1))
}

func ex4() {
	fmt.Println("Exercise 4: Keyed array literal")
	var arr1 [5]int
	arr1[0] = 7
	arr1[2] = 9
	arr1[4] = 11
	fmt.Println(arr1)
}

func ex5() {
	fmt.Println("Exercise 5: Assign and update elements")
	var arr1 [4]int
	for i:=0; i<4 ; i++ {
		arr1[i] = i + 1
	}
	arr1[2] = 99
	fmt.Println(arr1)
}

