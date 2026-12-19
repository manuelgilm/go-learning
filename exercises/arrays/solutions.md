# Solutions to 100 Go Array Exercises

Each solution below is a complete, runnable `package main` program that corresponds to the exercise with the same number in `exercises.md`.

Save a solution to a file and run it with for example `go run solution001.go`. Solutions favor clarity over cleverness and use standard-library packages only.

---

## Part 1: Array basics and literals

### 1. Zero-value array
```go
package main

import "fmt"

func main() {
	var a [5]int
	fmt.Println(a)
}
```
**Output:**
```text
[0 0 0 0 0]
```
Every element of an uninitialized array has the zero value of its element type; for `int`, that value is `0`.

### 2. Explicit array literal
```go
package main

import "fmt"

func main() {
	a := [4]string{"Go", "arrays", "are", "fixed"}
	fmt.Println(a)
}
```
**Output:**
```text
[Go arrays are fixed]
```

### 3. Ellipsis array literal
```go
package main

import "fmt"

func main() {
	a := [...]int{10, 20, 30, 40}
	fmt.Println(a, len(a))
}
```
**Output:**
```text
[10 20 30 40] 4
```
The compiler counts the elements and gives `a` type `[4]int`.

### 4. Keyed array literal
```go
package main

import "fmt"

func main() {
	a := [5]int{0: 7, 2: 9, 4: 11}
	fmt.Println(a)
}
```
**Output:**
```text
[7 0 9 0 11]
```
Indices not mentioned in the literal keep their zero value.

### 5. Assign and update elements
```go
package main

import "fmt"

func main() {
	var a [4]int
	for i := range a {
		a[i] = i + 1
	}
	a[2] = 99
	fmt.Println(a)
}
```
**Output:**
```text
[1 2 99 4]
```

### 6. Length, first, and last
```go
package main

import "fmt"

func main() {
	a := [6]int{3, 1, 4, 1, 5, 9}
	fmt.Println(len(a), a[0], a[len(a)-1])
}
```
**Output:**
```text
6 3 9
```

### 7. Iterate with a classic `for` loop
```go
package main

import "fmt"

func main() {
	a := [4]string{"zero", "one", "two", "three"}
	for i := 0; i < len(a); i++ {
		fmt.Printf("%d: %s\n", i, a[i])
	}
}
```
**Output:**
```text
0: zero
1: one
2: two
3: three
```

### 8. Iterate with `range`
```go
package main

import "fmt"

func main() {
	a := [5]int{2, 4, 6, 8, 10}
	sum := 0
	for _, v := range a {
		sum += v
	}
	fmt.Println(sum)
}
```
**Output:**
```text
30
```

### 9. Length is part of the type
```go
package main

import "fmt"

func main() {
	a := [3]int{1, 2, 3}
	b := [4]int{1, 2, 3, 4}

	fmt.Printf("a: %T, b: %T\n", a, b)

	// a = b
	// Compile error: cannot use b (variable of type [4]int) as [3]int value.
	// The length is part of the array type, so [3]int and [4]int are distinct types.
}
```
**Output:**
```text
a: [3]int, b: [4]int
```

### 10. Constant length expression
```go
package main

import "fmt"

func main() {
	const n = 4
	var a [n]int
	for i := range a {
		a[i] = i * i
	}
	fmt.Println(a)
}
```
**Output:**
```text
[0 1 4 9]
```

---

## Part 2: Value semantics, pointers, and equality

### 11. Copying an array
```go
package main

import "fmt"

func main() {
	a := [3]int{1, 2, 3}
	b := a
	b[0] = 99
	fmt.Println(a, b)
}
```
**Output:**
```text
[1 2 3] [99 2 3]
```
Assignment copies the entire array; `a` and `b` are independent.

### 12. Passing an array by value
```go
package main

import "fmt"

func modify(a [3]int) {
	a[0] = 99
}

func main() {
	a := [3]int{1, 2, 3}
	modify(a)
	fmt.Println(a)
}
```
**Output:**
```text
[1 2 3]
```
The function receives a copy of the array, so modifying its parameter does not affect the caller's array.

### 13. Mutating through a pointer to an array
```go
package main

import "fmt"

func modify(a *[3]int) {
	a[0] = 99 // shorthand for (*a)[0] = 99
}

func main() {
	a := [3]int{1, 2, 3}
	modify(&a)
	fmt.Println(a)
}
```
**Output:**
```text
[99 2 3]
```

### 14. Return an array from a function
```go
package main

import "fmt"

func squares() [5]int {
	var out [5]int
	for i := range out {
		out[i] = i * i
	}
	return out
}

func main() {
	fmt.Println(squares())
}
```
**Output:**
```text
[0 1 4 9 16]
```

### 15. Compare arrays with `==` and `!=`
```go
package main

import "fmt"

func main() {
	a := [4]int{1, 2, 3, 4}
	b := [4]int{1, 2, 3, 4}
	c := [4]int{1, 2, 3, 5}

	fmt.Println(a == b, a == c, a != c)
}
```
**Output:**
```text
true false true
```
Array equality compares element types and values; the element type must be comparable.

### 16. Find the first mismatch
```go
package main

import "fmt"

func firstMismatch(a, b [4]int) int {
	for i := range a {
		if a[i] != b[i] {
			return i
		}
	}
	return -1
}

func main() {
	a := [4]int{1, 2, 3, 4}
	b := [4]int{1, 2, 9, 4}
	c := [4]int{1, 2, 3, 4}

	fmt.Println(firstMismatch(a, b), firstMismatch(a, c))
}
```
**Output:**
```text
2 -1
```

### 17. Indexing a pointer to an array
```go
package main

import "fmt"

func main() {
	a := [3]int{10, 20, 30}
	p := &a

	p[0] = 1    // automatically dereferences p
	(*p)[1] = 2 // explicit dereference

	fmt.Println(a, len(p), p[2])
}
```
**Output:**
```text
[1 2 30] 3 30
```
Go allows indexing and `len` directly on a pointer to an array.

### 18. The range variable is a copy
```go
package main

import "fmt"

func tryRange(a [4]int) {
	for _, v := range a {
		v = 0 // changes only the local copy of the element
		_ = v // mark the copy as used
	}
	fmt.Println("range variable changed, array:", a)
}

func main() {
	a := [4]int{1, 2, 3, 4}
	tryRange(a)
	fmt.Println("caller:", a)

	// Correct way to mutate the array: use the index.
	for i := range a {
		a[i] = 0
	}
	fmt.Println("zeroed:", a)
}
```
**Output:**
```text
range variable changed, array: [1 2 3 4]
caller: [1 2 3 4]
zeroed: [0 0 0 0]
```

### 19. Array as a map key
```go
package main

import "fmt"

func main() {
	pairs := [6][2]int{{1, 2}, {3, 4}, {1, 2}, {5, 6}, {3, 4}, {1, 2}}
	counts := make(map[[2]int]int)

	for _, p := range pairs {
		counts[p]++
	}

	k1 := [2]int{1, 2}
	k2 := [2]int{3, 4}
	k3 := [2]int{5, 6}
	fmt.Println(counts[k1], counts[k2], counts[k3])
}
```
**Output:**
```text
3 2 1
```
Arrays are comparable when their element type is comparable, so they can be used as map keys.

### 20. Swap two whole arrays
```go
package main

import "fmt"

func swap(a, b *[3]int) {
	*a, *b = *b, *a
}

func main() {
	a := [3]int{1, 2, 3}
	b := [3]int{7, 8, 9}
	swap(&a, &b)
	fmt.Println(a, b)
}
```
**Output:**
```text
[7 8 9] [1 2 3]
```

---

## Part 3: Core algorithms (21–26)

### 21. Aggregate stats in one pass
```go
package main

import "fmt"

func main() {
	a := [5]int{1, 2, 3, 4, 5}
	sum, minV, maxV := 0, a[0], a[0]
	for _, v := range a {
		sum += v
		if v < minV {
			minV = v
		}
		if v > maxV {
			maxV = v
		}
	}
	fmt.Println(sum, minV, maxV, len(a))
}
```
**Output:**
```text
15 1 5 5
```

### 22. Reverse an array in place
```go
package main

import "fmt"

func main() {
	a := [5]int{1, 2, 3, 4, 5}
	for i, j := 0, len(a)-1; i < j; i, j = i+1, j-1 {
		a[i], a[j] = a[j], a[i]
	}
	fmt.Println(a)
}
```
**Output:**
```text
[5 4 3 2 1]
```

### 23. Rotate left in place
```go
package main

import "fmt"

func main() {
	a := [6]int{1, 2, 3, 4, 5, 6}
	k := 2
	rev := func(i, j int) {
		for i < j {
			a[i], a[j] = a[j], a[i]
			i++
			j--
		}
	}
	rev(0, k-1)
	rev(k, len(a)-1)
	rev(0, len(a)-1)
	fmt.Println(a)
}
```
**Output:**
```text
[3 4 5 6 1 2]
```

### 24. Compact duplicates in place
```go
package main

import "fmt"

func main() {
	a := [8]int{1, 1, 2, 2, 2, 3, 4, 4}
	w := 1
	for i := 1; i < len(a); i++ {
		if a[i] != a[w-1] {
			a[w] = a[i]
			w++
		}
	}
	fmt.Println(a[:w], w)
}
```
**Output:**
```text
[1 2 3 4] 4
```

### 25. Linear search and count
```go
package main

import "fmt"

func main() {
	a := [8]int{1, 2, 1, 3, 1, 4, 2, 1}
	first, count := -1, 0
	for i, v := range a {
		if v == 1 {
			if first == -1 {
				first = i
			}
			count++
		}
	}
	fmt.Println(first, count)
}
```
**Output:**
```text
0 4
```

### 26. Binary search
```go
package main

import "fmt"

func main() {
	binarySearch := func(a [8]int, target int) int {
		lo, hi := 0, len(a)-1
		for lo <= hi {
			mid := lo + (hi-lo)/2
			if a[mid] == target {
				return mid
			} else if a[mid] < target {
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
		return -1
	}
	a := [8]int{-5, -1, 0, 3, 7, 9, 12, 20}
	fmt.Println(binarySearch(a, 9), binarySearch(a, 8))
}
```
**Output:**
```text
5 -1
```

---

## Part 4: Structs, matrices, and interop (27–29)

### 27. Sort an array of structs
```go
package main

import (
	"fmt"
	"sort"
)

func main() {
	type Person struct {
		Name string
		Age  int
	}
	p := [3]Person{{"Ana", 31}, {"Luis", 25}, {"Mia", 29}}
	sort.Slice(p[:], func(i, j int) bool { return p[i].Age < p[j].Age })
	fmt.Println(p)
}
```
**Output:**
```text
[{Luis 25} {Mia 29} {Ana 31}]
```

### 28. Transpose a 3x3 matrix
```go
package main

import "fmt"

func main() {
	var a [3][3]int = [3][3]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	for i := 0; i < 3; i++ {
		for j := i + 1; j < 3; j++ {
			a[i][j], a[j][i] = a[j][i], a[i][j]
		}
	}
	fmt.Println(a)
}
```
**Output:**
```text
[[1 4 7] [2 5 8] [3 6 9]]
```

### 29. Array-slice interop and copying
```go
package main

import "fmt"

func main() {
	a := [5]int{1, 2, 3, 4, 5}
	s := a[1:4]
	s[0] = 99
	fmt.Println(a, len(s), cap(s))
	b := [4]int{10, 20, 30, 40}
	c := b
	c[0] = 1
	fmt.Println(b, c)
}
```
**Output:**
```text
[1 99 3 4 5] 3 4
[10 20 30 40] [1 20 30 40]
```

---

## Part 5: Capstone (30)

### 30. Fixed-size circular buffer capstone
```go
package main

import "fmt"

func main() {
	type Ring struct {
		data       [4]int
		head, size int
	}
	push := func(r *Ring, v int) bool {
		if r.size == len(r.data) {
			return false
		}
		r.data[(r.head+r.size)%len(r.data)] = v
		r.size++
		return true
	}
	pop := func(r *Ring) (int, bool) {
		if r.size == 0 {
			return 0, false
		}
		v := r.data[r.head]
		r.head = (r.head + 1) % len(r.data)
		r.size--
		return v, true
	}
	var r Ring
	push(&r, 1)
	push(&r, 2)
	push(&r, 3)
	push(&r, 4)
	fmt.Print(push(&r, 5), " ")
	v, _ := pop(&r)
	fmt.Print(v, " ")
	v, _ = pop(&r)
	fmt.Print(v, " ")
	fmt.Print(push(&r, 5), " ")
	for r.size > 0 {
		v, _ = pop(&r)
		if r.size > 0 {
			fmt.Print(v, " ")
		} else {
			fmt.Println(v)
		}
	}
}
```
**Output:**
```text
false 1 2 true 3 4 5
```
