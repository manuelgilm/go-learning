package main 

import "fmt"

func main() {
	var arr1 [3]int
	// assigning values manually
	arr1[0] = 1
	arr1[1] = 2
	// arr1[1] = "4" This does not work. it has to be int
 	arr1[2] = 3
	fmt.Println(arr1)
	arr1[2] = 4
	fmt.Println(arr1)
	// arr1[3] = 5 This does not work
	// defining an array with values
	var arr2 [3]int = [3]int{1,2,3}
	fmt.Println(arr2)
	var arr3 [3]int = [...]int{1,2,3}
	fmt.Println(arr3)

	fmt.Println("Operations with Arrays")
	// arr4 := arr3 +arr2 This is not possible
	fmt.Println(&arr3)
	fmt.Println(&arr3[0])
	fmt.Println(&arr3[1])
	fmt.Println(&arr3[2])
}