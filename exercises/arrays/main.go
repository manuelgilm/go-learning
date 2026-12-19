package main

import "fmt"

func main() {
	ex1()
	ex2()
	ex3()
	ex4()
	ex5()
	ex6()
	ex7()
	ex8()
	ex9()
	ex10()
	ex11()
	ex12()
	ex13()
	ex14()
	ex15()
	ex16()
	ex17()
	ex18()
	ex19()
	ex20()
	ex21()
	ex22()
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

func ex6() {
	fmt.Println("Exercise 6: Length, first, and last")
	a := [6]int{3,1,4,1,5,9}
	fmt.Println(len(a), a[0], a[len(a)-1])
}

func ex7() {
	fmt.Println("Exercise 7: Iterate with a classic for loop")
	a := [4]string{"zero","one","two","three"}
	for i:=0; i<len(a); i++ {
		fmt.Printf("%v: %v \n",i,a[i])
	}
}

func ex8() {
	fmt.Println("Exercise 8: Iterate with range")
	a := [5]int{2,4,6,8,10}
	sum := 0
	for _, v := range(a) {
		sum += v
	}
	fmt.Println(sum)
}

func ex9() {
	fmt.Println("Exercise 9: Length is part of the type")
	a := [3]int{1,2,3}
	b := [4]int{1,2,3,4}

	fmt.Printf("a: %T, b: %T \n", a, b)
//	if a == b { This is not even possible when a != b (len)
//		fmt.Println("True")
//	} else {
//		fmt.Println("False")
//	}
	// lenght is part of the type so a != b
}

func ex10() {
	const n = 4
	var a [n]int
	for i := 0; i<len(a) ; i++ {
		a[i] = i*i
	}
	fmt.Println(a)
}

func ex11() {
	fmt.Println("Exercise 11: Copying an array")
	a:= [3]int{1,2,3}
	b:=a
	b[0] = 99
	fmt.Println("A ", a)
	fmt.Println("B ", b)
}

func ex12() {
	fmt.Println("Exercise 12: Passing an array by value")

	modify := func (a [3]int) {
		a[0] = 99
		fmt.Println(a)
	}
	arr := [3]int{1,2,3}
	modify(arr)
	fmt.Println(arr)
	// the function modifies a copy of arr, so it does not change (modify)
	// the "real" arr
}

func ex13() {
	fmt.Println("Exercise 13: Mutating through a pointer to an array")
	modify := func(a *[3]int) {
		a[0] = 99
		fmt.Println(a)
	}
	arr := [3]int{1,2,3}
	modify(&arr)
	fmt.Println(arr)
}

func ex14(){
	fmt.Println("Exercise 14: Return an array from a function")
	squares := func () [5]int {
		var arr [5]int
		for i:= 0; i < len(arr); i++ {
			arr[i] = i*i
		}
		return arr
	}

	sq := squares()
	fmt.Println(sq)
}

func ex15() {
	fmt.Println("Exercise 15: Compare arrays with == and !=")
	a := [4]int{1, 2, 3, 4}
	b := [4]int{1, 2, 3, 4}
	c := [4]int{1, 2, 3, 5}

	fmt.Println(a==b, a==c, a!=c)
}

func ex16() {
	fmt.Println("Exercise 16: Find the first mismatch")
	firstMatch := func(a, b [4]int) int {
		differ := 0
		if a == b {
			differ = -1
		} else {
			for i:=0; i <= len(a)-1; i++ {
				if a[i] != b[i] {
					differ = i
				}
			}
		}
		return differ
	}
	different := firstMatch([4]int{1,2,3,4}, [4]int{1,2,9,4})
	equal := firstMatch([4]int{1,2,3,4}, [4]int{1,2,3,4})
	fmt.Println(different, equal)
}

func ex17() {
	fmt.Println("Exercise 17: Indexing a pointer to an array")
	a := [3]int{10, 20, 30}
	p := &a
	p[0] = 1
	(*p)[1] = 2
	fmt.Println(a, len(p), p[2])
}

func ex18() {
	fmt.Println("Exercise 18: The range variable is a copy")
	zero := func(a [4]int) {
		for _,v := range(a) {
			v = 0
			_ = v // mark as a used
		}
		fmt.Println("Caller: ",a)
	}
	arr := [4]int{1,2,3,4}
	zero(arr)
	for i, _ := range(arr) {
		arr[i] = 0
	}
	fmt.Println("zeroed: ", arr)
}

func ex19() {
	fmt.Println("Exercise 19: Array as a map key")
	pairs := [6][2]int{{1, 2}, {3, 4}, {1, 2}, {5, 6}, {3, 4}, {1, 2}}
	var counter = make(map[[2]int]int)
	for _, pair := range(pairs) {
		counter[pair] +=1
	}
	fmt.Println(counter[[2]int{1,2}],counter[[2]int{3,4}],counter[[2]int{5,6}])
}

func ex20() {
	fmt.Println("Exercise 20: Swap two whole arrays")
	swap := func(a, b *[3]int) {
		// mine implementation, it works but adds more code
		//var aux *[3]int
		//aux = a
		//a = b
		//b = aux
		*a, *b = *b, *a
		fmt.Println(*a, *b)
	}
	a := [3]int{1,2,3}
	b := [3]int{7,8,9}
	swap(&a, &b)

}

func ex21() {
	fmt.Println("Exercise 21: Aggregate stats in one pass")
	a:= [5]int{1,2,3,4,5}
//	var sum int = 0
//	var min int = a[0]
//  var max int = a[0]
	sum, min, max := 0, a[0], a[0]
	for i, v:= range(a) {
		sum += v
		if min > a[i] {
			min = a[i]
		} else if max < a[i]{
			max = a[i]
		}
	}
	fmt.Printf("%v %v %v %v \n",sum, min, max, len(a))
}

func ex22() {
	fmt.Println("Exercise 22: Reverse an array in place")
	reverse := func(a *[5]int) {
		j := len(a)-1
		for i:=0 ; i < j ; i ++ {
			a[i], a[j] = a[j], a[i]
			j -= 1
		}
	}
	var arr [5]int = [5]int{1,2,3,4,5}
	reverse(&arr)
	fmt.Println(arr)
}