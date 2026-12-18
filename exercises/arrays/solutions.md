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

## Part 3: Core traversal algorithms

### 21. Sum of elements
```go
package main

import "fmt"

func sum(a [5]int) int {
	total := 0
	for _, v := range a {
		total += v
	}
	return total
}

func main() {
	fmt.Println(sum([5]int{2, 4, 6, 8, 10}))
}
```
**Output:**
```text
30
```

### 22. Average of elements
```go
package main

import "fmt"

func main() {
	a := [5]int{8, 12, 16, 20, 24}
	sum := 0
	for _, v := range a {
		sum += v
	}
	average := float64(sum) / float64(len(a))
	fmt.Printf("%.2f\n", average)
}
```
**Output:**
```text
16.00
```

### 23. Minimum and maximum in one pass
```go
package main

import "fmt"

func minMax(a [7]int) (int, int) {
	minV, maxV := a[0], a[0]
	for i := 1; i < len(a); i++ {
		if a[i] < minV {
			minV = a[i]
		}
		if a[i] > maxV {
			maxV = a[i]
		}
	}
	return minV, maxV
}

func main() {
	minV, maxV := minMax([7]int{4, -2, 9, 0, 7, 3, 1})
	fmt.Println(minV, maxV)
}
```
**Output:**
```text
-2 9
```

### 24. Count positive, negative, and zero
```go
package main

import "fmt"

func main() {
	a := [8]int{3, -1, 0, 5, -7, 0, 8, 2}
	positive, negative, zero := 0, 0, 0

	for _, v := range a {
		switch {
		case v > 0:
			positive++
		case v < 0:
			negative++
		default:
			zero++
		}
	}

	fmt.Println(positive, negative, zero)
}
```
**Output:**
```text
4 2 2
```

### 25. Reverse an array in place
```go
package main

import "fmt"

func reverse(a *[6]int) {
	n := len(*a)
	for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
		a[i], a[j] = a[j], a[i]
	}
}

func main() {
	a := [6]int{1, 2, 3, 4, 5, 6}
	reverse(&a)
	fmt.Println(a)
}
```
**Output:**
```text
[6 5 4 3 2 1]
```

### 26. Linear search
```go
package main

import "fmt"

func linearSearch(a [6]int, target int) int {
	for i, v := range a {
		if v == target {
			return i
		}
	}
	return -1
}

func main() {
	a := [6]int{10, 20, 30, 40, 50, 60}
	fmt.Println(linearSearch(a, 40), linearSearch(a, 99))
}
```
**Output:**
```text
3 -1
```

### 27. Count occurrences of a target
```go
package main

import "fmt"

func countTarget(a [8]int, target int) int {
	count := 0
	for _, v := range a {
		if v == target {
			count++
		}
	}
	return count
}

func main() {
	a := [8]int{1, 2, 1, 3, 1, 4, 2, 1}
	fmt.Println(countTarget(a, 1))
}
```
**Output:**
```text
4
```

### 28. Second largest distinct value
```go
package main

import "fmt"

func secondLargest(a [6]int) (int, bool) {
	largest := a[0]
	second := a[0]
	hasSecond := false

	for i := 1; i < len(a); i++ {
		v := a[i]
		if v > largest {
			second = largest
			largest = v
			hasSecond = true
		} else if v < largest && (!hasSecond || v > second) {
			second = v
			hasSecond = true
		}
	}

	if !hasSecond {
		return 0, false
	}
	return second, true
}

func main() {
	v, ok := secondLargest([6]int{10, 5, 8, 20, 20, 15})
	fmt.Println(v, ok)

	v, ok = secondLargest([6]int{5, 5, 5, 5, 5, 5})
	fmt.Println(v, ok)
}
```
**Output:**
```text
15 true
0 false
```
Equal values do not count as a distinct second largest value.

### 29. Compact duplicates in a sorted array
```go
package main

import "fmt"

func compactUnique(a *[8]int) int {
	if len(*a) == 0 {
		return 0
	}

	write := 1
	for i := 1; i < len(*a); i++ {
		if a[i] != a[write-1] {
			a[write] = a[i]
			write++
		}
	}
	return write
}

func main() {
	a := [8]int{1, 1, 2, 2, 2, 3, 4, 4}
	n := compactUnique(&a)
	fmt.Println(a[:n], n)
}
```
**Output:**
```text
[1 2 3 4] 4
```
The array's length cannot change, so the unique values are written into a prefix and the new logical length is returned.

### 30. Rotate left in place
```go
package main

import "fmt"

func rotateLeft(a *[6]int, k int) {
	n := len(*a)
	k %= n
	if k < 0 {
		k += n
	}

	reverseRange := func(i, j int) {
		for i < j {
			a[i], a[j] = a[j], a[i]
			i++
			j--
		}
	}

	reverseRange(0, k-1)
	reverseRange(k, n-1)
	reverseRange(0, n-1)
}

func main() {
	a := [6]int{1, 2, 3, 4, 5, 6}
	rotateLeft(&a, 2)
	fmt.Println(a)
}
```
**Output:**
```text
[3 4 5 6 1 2]
```

### 31. Rotate right in place
```go
package main

import "fmt"

func rotateRight(a *[6]int, k int) {
	n := len(*a)
	k %= n
	if k < 0 {
		k += n
	}

	reverseRange := func(i, j int) {
		for i < j {
			a[i], a[j] = a[j], a[i]
			i++
			j--
		}
	}

	reverseRange(0, n-1)
	reverseRange(0, k-1)
	reverseRange(k, n-1)
}

func main() {
	a := [6]int{1, 2, 3, 4, 5, 6}
	rotateRight(&a, 2)
	fmt.Println(a)
}
```
**Output:**
```text
[5 6 1 2 3 4]
```

### 32. Move zeroes to the end
```go
package main

import "fmt"

func moveZeroes(a *[7]int) {
	write := 0
	for i := 0; i < len(*a); i++ {
		if a[i] != 0 {
			a[write] = a[i]
			write++
		}
	}
	for ; write < len(*a); write++ {
		a[write] = 0
	}
}

func main() {
	a := [7]int{0, 1, 0, 3, 12, 0, 5}
	moveZeroes(&a)
	fmt.Println(a)
}
```
**Output:**
```text
[1 3 12 5 0 0 0]
```

### 33. Evens before odds (stable partition)
```go
package main

import "fmt"

func evensThenOdds(a *[8]int) {
	var tmp [8]int
	write := 0

	for _, v := range a {
		if v%2 == 0 {
			tmp[write] = v
			write++
		}
	}
	for _, v := range a {
		if v%2 != 0 {
			tmp[write] = v
			write++
		}
	}

	*a = tmp
}

func main() {
	a := [8]int{1, 2, 3, 4, 5, 6, 7, 8}
	evensThenOdds(&a)
	fmt.Println(a)
}
```
**Output:**
```text
[2 4 6 8 1 3 5 7]
```
Individual passes over the array preserve the relative order of each group.

### 34. Digit frequency with a fixed array
```go
package main

import "fmt"

func main() {
	a := [12]int{1, 2, 2, 9, 0, 3, 2, 9, 9, 1, 4, 2}
	var freq [10]int

	for _, v := range a {
		if v >= 0 && v <= 9 {
			freq[v]++
		}
	}

	for digit, count := range freq {
		if count > 0 {
			fmt.Printf("%d: %d\n", digit, count)
		}
	}
}
```
**Output:**
```text
0: 1
1: 2
2: 4
3: 1
4: 1
9: 3
```

### 35. Array palindrome check
```go
package main

import "fmt"

func isPalindrome(a [7]int) bool {
	for i, j := 0, len(a)-1; i < j; i, j = i+1, j-1 {
		if a[i] != a[j] {
			return false
		}
	}
	return true
}

func main() {
	fmt.Println(
		isPalindrome([7]int{1, 2, 3, 4, 3, 2, 1}),
		isPalindrome([7]int{1, 2, 3, 4, 5, 6, 7}),
	)
}
```
**Output:**
```text
true false
```

---

## Part 4: Transformations, filtering, and aggregates

### 36. Double every element
```go
package main

import "fmt"

func double(a [5]int) [5]int {
	var out [5]int
	for i, v := range a {
		out[i] = v * 2
	}
	return out
}

func main() {
	a := [5]int{1, 2, 3, 4, 5}
	fmt.Println(a, double(a))
}
```
**Output:**
```text
[1 2 3 4 5] [2 4 6 8 10]
```

### 37. Filter even numbers
```go
package main

import "fmt"

func filterEvens(a [8]int) ([8]int, int) {
	var out [8]int
	count := 0
	for _, v := range a {
		if v%2 == 0 {
			out[count] = v
			count++
		}
	}
	return out, count
}

func main() {
	evens, n := filterEvens([8]int{1, 2, 3, 4, 5, 6, 7, 8})
	fmt.Println(evens[:n], n)
}
```
**Output:**
```text
[2 4 6 8] 4
```

### 38. Clamp values to a range
```go
package main

import "fmt"

func clamp(a [6]int, lo, hi int) [6]int {
	var out [6]int
	for i, v := range a {
		switch {
		case v < lo:
			out[i] = lo
		case v > hi:
			out[i] = hi
		default:
			out[i] = v
		}
	}
	return out
}

func main() {
	fmt.Println(clamp([6]int{-5, 0, 5, 10, 15, 20}, 0, 10))
}
```
**Output:**
```text
[0 0 5 10 10 10]
```

### 39. Running sum
```go
package main

import "fmt"

func runningSum(a [6]int) [6]int {
	var out [6]int
	sum := 0
	for i, v := range a {
		sum += v
		out[i] = sum
	}
	return out
}

func main() {
	fmt.Println(runningSum([6]int{1, 2, 3, 4, 5, 6}))
}
```
**Output:**
```text
[1 3 6 10 15 21]
```

### 40. Adjacent differences
```go
package main

import "fmt"

func differences(a [6]int) [5]int {
	var out [5]int
	for i := 0; i < len(out); i++ {
		out[i] = a[i+1] - a[i]
	}
	return out
}

func main() {
	fmt.Println(differences([6]int{3, 5, 2, 10, 4, 4}))
}
```
**Output:**
```text
[2 -3 8 -6 0]
```

### 41. Map numbers to signs
```go
package main

import "fmt"

func signs(a [7]int) [7]int {
	var out [7]int
	for i, v := range a {
		switch {
		case v > 0:
			out[i] = 1
		case v < 0:
			out[i] = -1
		default:
			out[i] = 0
		}
	}
	return out
}

func main() {
	fmt.Println(signs([7]int{-3, 0, 5, -1, 8, 0, 2}))
}
```
**Output:**
```text
[-1 0 1 -1 1 0 1]
```

### 42. Count values greater than a threshold
```go
package main

import "fmt"

func countGreater(a [7]int, threshold int) int {
	count := 0
	for _, v := range a {
		if v > threshold {
			count++
		}
	}
	return count
}

func main() {
	fmt.Println(countGreater([7]int{10, 3, 25, 7, 18, 2, 30}, 10))
}
```
**Output:**
```text
3
```

### 43. Find all matching indices
```go
package main

import "fmt"

func findAll(a [8]int, target int) ([8]int, int) {
	var indices [8]int
	count := 0
	for i, v := range a {
		if v == target {
			indices[count] = i
			count++
		}
	}
	return indices, count
}

func main() {
	indices, count := findAll([8]int{4, 2, 4, 7, 4, 1, 4, 9}, 4)
	fmt.Println(indices[:count], count)
}
```
**Output:**
```text
[0 2 4 6] 4
```

### 44. Merge two sorted arrays
```go
package main

import "fmt"

func mergeSorted(a [3]int, b [4]int) [7]int {
	var out [7]int
	i, j, k := 0, 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			out[k] = a[i]
			i++
		} else {
			out[k] = b[j]
			j++
		}
		k++
	}
	for i < len(a) {
		out[k] = a[i]
		i++
		k++
	}
	for j < len(b) {
		out[k] = b[j]
		j++
		k++
	}
	return out
}

func main() {
	fmt.Println(mergeSorted([3]int{1, 4, 9}, [4]int{2, 3, 10, 12}))
}
```
**Output:**
```text
[1 2 3 4 9 10 12]
```

### 45. Even-index and odd-index sums
```go
package main

import "fmt"

func main() {
	a := [7]int{10, 20, 30, 40, 50, 60, 70}
	evenIndexSum, oddIndexSum := 0, 0

	for i, v := range a {
		if i%2 == 0 {
			evenIndexSum += v
		} else {
			oddIndexSum += v
		}
	}

	fmt.Println(evenIndexSum, oddIndexSum)
}
```
**Output:**
```text
160 120
```

### 46. Replace all occurrences in place
```go
package main

import "fmt"

func replace(a *[8]int, old, newVal int) int {
	count := 0
	for i := range a {
		if a[i] == old {
			a[i] = newVal
			count++
		}
	}
	return count
}

func main() {
	a := [8]int{1, 3, 2, 3, 5, 3, 0, 3}
	count := replace(&a, 3, 9)
	fmt.Println(a, count)
}
```
**Output:**
```text
[1 9 2 9 5 9 0 9] 4
```

### 47. Unique elements in first-seen order
```go
package main

import "fmt"

func unique(a [9]int) ([9]int, int) {
	var out [9]int
	n := 0

	for _, v := range a {
		found := false
		for i := 0; i < n; i++ {
			if out[i] == v {
				found = true
				break
			}
		}
		if !found {
			out[n] = v
			n++
		}
	}
	return out, n
}

func main() {
	values, n := unique([9]int{3, 1, 3, 2, 1, 5, 2, 7, 7})
	fmt.Println(values[:n], n)
}
```
**Output:**
```text
[3 1 2 5 7] 5
```

### 48. Product of non-zero elements
```go
package main

import "fmt"

func productNonZero(a [6]int) int {
	product := 1
	for _, v := range a {
		if v != 0 {
			product *= v
		}
	}
	return product
}

func main() {
	fmt.Println(productNonZero([6]int{2, 0, 3, -1, 4, 0}))
}
```
**Output:**
```text
-24
```

### 49. Normalize to the range [0, 1]
```go
package main

import "fmt"

func normalize(a [5]float64) [5]float64 {
	var out [5]float64

	minV, maxV := a[0], a[0]
	for i := 1; i < len(a); i++ {
		if a[i] < minV {
			minV = a[i]
		}
		if a[i] > maxV {
			maxV = a[i]
		}
	}

	if maxV == minV {
		return out
	}

	for i, v := range a {
		out[i] = (v - minV) / (maxV - minV)
	}
	return out
}

func main() {
	out := normalize([5]float64{10, 20, 30, 40, 50})
	fmt.Print("[")
	for i, v := range out {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Printf("%.2f", v)
	}
	fmt.Println("]")
}
```
**Output:**
```text
[0.00 0.25 0.50 0.75 1.00]
```

### 50. `all` and `any` predicates
```go
package main

import "fmt"

func allPositive(a [6]int) bool {
	for _, v := range a {
		if v <= 0 {
			return false
		}
	}
	return true
}

func anyNegative(a [6]int) bool {
	for _, v := range a {
		if v < 0 {
			return true
		}
	}
	return false
}

func main() {
	a := [6]int{2, 4, 6, 8, 10, 12}
	b := [6]int{2, -4, 6, 8, -10, 12}

	fmt.Println(allPositive(a), allPositive(b), anyNegative(a), anyNegative(b))
}
```
**Output:**
```text
true false false true
```

---

## Part 5: Searching and sorting

### 51. Iterative binary search
```go
package main

import "fmt"

func binarySearch(a [8]int, target int) int {
	lo, hi := 0, len(a)-1

	for lo <= hi {
		mid := lo + (hi-lo)/2
		switch {
		case a[mid] == target:
			return mid
		case a[mid] < target:
			lo = mid + 1
		default:
			hi = mid - 1
		}
	}
	return -1
}

func main() {
	a := [8]int{-5, -1, 0, 3, 7, 9, 12, 20}
	fmt.Println(binarySearch(a, 9), binarySearch(a, 8))
}
```
**Output:**
```text
5 -1
```

### 52. Lower bound
```go
package main

import "fmt"

func lowerBound(a [8]int, target int) int {
	lo, hi := 0, len(a)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if a[mid] < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

func main() {
	a := [8]int{1, 2, 2, 2, 4, 5, 7, 9}
	fmt.Println(lowerBound(a, 2), lowerBound(a, 3), lowerBound(a, 10))
}
```
**Output:**
```text
1 4 8
```
`lowerBound(a, 10)` returns `8`, which is also the index where `10` would be inserted to keep the array sorted.

### 53. Upper bound
```go
package main

import "fmt"

func upperBound(a [8]int, target int) int {
	lo, hi := 0, len(a)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if a[mid] <= target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

func main() {
	a := [8]int{1, 2, 2, 2, 4, 5, 7, 9}
	fmt.Println(upperBound(a, 2), upperBound(a, 3), upperBound(a, 9))
}
```
**Output:**
```text
4 4 8
```

### 54. Count occurrences in a sorted array
```go
package main

import "fmt"

func countInSorted(a [8]int, target int) int {
	// Find the first index with a[index] >= target.
	lo, hi := 0, len(a)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if a[mid] < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	left := lo

	// Find the first index with a[index] > target.
	lo, hi = 0, len(a)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if a[mid] <= target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	right := lo

	return right - left
}

func main() {
	a := [8]int{1, 2, 2, 2, 4, 5, 7, 9}
	fmt.Println(countInSorted(a, 2), countInSorted(a, 5), countInSorted(a, 6))
}
```
**Output:**
```text
3 1 0
```
When `target` is absent, the two binary searches return the same insertion point, so the difference is `0`.

### 55. Bubble sort in place
```go
package main

import "fmt"

func bubbleSort(a *[6]int) {
	n := len(*a)
	for i := 0; i < n-1; i++ {
		swapped := false
		for j := 0; j < n-1-i; j++ {
			if a[j] > a[j+1] {
				a[j], a[j+1] = a[j+1], a[j]
				swapped = true
			}
		}
		if !swapped {
			break
		}
	}
}

func main() {
	a := [6]int{5, 1, 4, 2, 8, 3}
	bubbleSort(&a)
	fmt.Println(a)
}
```
**Output:**
```text
[1 2 3 4 5 8]
```

### 56. Selection sort in place
```go
package main

import "fmt"

func selectionSort(a *[6]int) {
	n := len(*a)
	for i := 0; i < n-1; i++ {
		minIndex := i
		for j := i + 1; j < n; j++ {
			if a[j] < a[minIndex] {
				minIndex = j
			}
		}
		if minIndex != i {
			a[i], a[minIndex] = a[minIndex], a[i]
		}
	}
}

func main() {
	a := [6]int{29, 10, 14, 37, 13, 10}
	selectionSort(&a)
	fmt.Println(a)
}
```
**Output:**
```text
[10 10 13 14 29 37]
```

### 57. Insertion sort in place
```go
package main

import "fmt"

func insertionSort(a *[6]int) {
	for i := 1; i < len(*a); i++ {
		key := a[i]
		j := i - 1
		for j >= 0 && a[j] > key {
			a[j+1] = a[j]
			j--
		}
		a[j+1] = key
	}
}

func main() {
	a := [6]int{12, 11, 13, 5, 6, 7}
	insertionSort(&a)
	fmt.Println(a)
}
```
**Output:**
```text
[5 6 7 11 12 13]
```

### 58. Sort descending with `sort.Slice`
```go
package main

import (
	"fmt"
	"sort"
)

func main() {
	a := [7]int{3, 1, 4, 1, 5, 9, 2}
	sort.Slice(a[:], func(i, j int) bool {
		return a[i] > a[j]
	})
	fmt.Println(a)
}
```
**Output:**
```text
[9 5 4 3 2 1 1]
```
`a[:]` creates a slice that views the array's storage, so sorting the slice sorts the array itself.

### 59. Sort an array of structs
```go
package main

import (
	"fmt"
	"sort"
)

type Person struct {
	Name string
	Age  int
}

func main() {
	people := [3]Person{{"Ana", 31}, {"Luis", 25}, {"Mia", 31}}

	sort.Slice(people[:], func(i, j int) bool {
		if people[i].Age == people[j].Age {
			return people[i].Name < people[j].Name
		}
		return people[i].Age < people[j].Age
	})

	fmt.Println(people)
}
```
**Output:**
```text
[{Luis 25} {Ana 31} {Mia 31}]
```

### 60. Check whether an array is sorted
```go
package main

import "fmt"

func isSorted(a [6]int) bool {
	for i := 1; i < len(a); i++ {
		if a[i] < a[i-1] {
			return false
		}
	}
	return true
}

func main() {
	fmt.Println(
		isSorted([6]int{1, 2, 2, 5, 7, 9}),
		isSorted([6]int{1, 3, 2, 4, 5, 6}),
	)
}
```
**Output:**
```text
true false
```

### 61. First duplicate value's index
```go
package main

import "fmt"

func firstDuplicate(a [7]int) int {
	seen := make(map[int]bool)
	for i, v := range a {
		if seen[v] {
			return i
		}
		seen[v] = true
	}
	return -1
}

func main() {
	a := [7]int{4, 7, 1, 7, 4, 9, 1}
	b := [7]int{1, 2, 3, 4, 5, 6, 7}
	fmt.Println(firstDuplicate(a), firstDuplicate(b))
}
```
**Output:**
```text
3 -1
```

### 62. Find the missing number
```go
package main

import "fmt"

func missingNumber(a [9]int) int {
	n := len(a) + 1 // The sequence should contain 1 through 10.
	expected := n * (n + 1) / 2
	sum := 0
	for _, v := range a {
		sum += v
	}
	return expected - sum
}

func main() {
	fmt.Println(missingNumber([9]int{1, 2, 3, 5, 6, 7, 8, 9, 10}))
}
```
**Output:**
```text
4
```

### 63. Majority element
```go
package main

import "fmt"

func majority(a [9]int) (int, bool) {
	candidate := 0
	count := 0

	// Boyer-Moore voting phase.
	for _, v := range a {
		if count == 0 {
			candidate = v
			count = 1
		} else if v == candidate {
			count++
		} else {
			count--
		}
	}

	// Verification phase: the candidate must appear more than n/2 times.
	count = 0
	for _, v := range a {
		if v == candidate {
			count++
		}
	}
	if count > len(a)/2 {
		return candidate, true
	}
	return 0, false
}

func main() {
	v, ok := majority([9]int{2, 2, 1, 2, 3, 2, 2, 4, 2})
	fmt.Println(v, ok)

	v, ok = majority([9]int{1, 2, 2, 3, 2, 1, 1, 3, 1})
	fmt.Println(v, ok)
}
```
**Output:**
```text
2 true
0 false
```
The voting phase finds a possible majority candidate in O(n) time; the second pass verifies it.

### 64. Two-sum on a sorted array
```go
package main

import "fmt"

func twoSumSorted(a [7]int, target int) (int, int, bool) {
	i, j := 0, len(a)-1

	for i < j {
		sum := a[i] + a[j]
		switch {
		case sum == target:
			return i, j, true
		case sum < target:
			i++
		default:
			j--
		}
	}
	return -1, -1, false
}

func main() {
	a := [7]int{1, 2, 4, 7, 11, 15, 20}
	i, j, ok := twoSumSorted(a, 13)
	fmt.Println(i, j, ok)

	i, j, ok = twoSumSorted(a, 100)
	fmt.Println(i, j, ok)
}
```
**Output:**
```text
1 4 true
-1 -1 false
```

### 65. Counting sort for digits
```go
package main

import "fmt"

func countingSort(a [10]int) [10]int {
	var counts [10]int
	for _, v := range a {
		if v >= 0 && v < 10 {
			counts[v]++
		}
	}

	var out [10]int
	k := 0
	for digit, count := range counts {
		for c := 0; c < count; c++ {
			out[k] = digit
			k++
		}
	}
	return out
}

func main() {
	fmt.Println(countingSort([10]int{4, 2, 2, 8, 3, 3, 1, 0, 9, 2}))
}
```
**Output:**
```text
[0 1 2 2 2 3 3 4 8 9]
```

---

## Part 6: Two-dimensional arrays and matrices

### 66. Fill a 2×3 grid
```go
package main

import "fmt"

func main() {
	var grid [2][3]int
	for r := 0; r < len(grid); r++ {
		for c := 0; c < len(grid[r]); c++ {
			grid[r][c] = r*10 + c
		}
	}

	for _, row := range grid {
		fmt.Println(row)
	}
}
```
**Output:**
```text
[0 1 2]
[10 11 12]
```

### 67. Sum a 3×3 matrix
```go
package main

import "fmt"

func main() {
	a := [3][3]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	sum := 0
	for _, row := range a {
		for _, v := range row {
			sum += v
		}
	}
	fmt.Println(sum)
}
```
**Output:**
```text
45
```

### 68. Row sums
```go
package main

import "fmt"

func rowSums(a [3][4]int) [3]int {
	var sums [3]int
	for r := range a {
		for _, v := range a[r] {
			sums[r] += v
		}
	}
	return sums
}

func main() {
	a := [3][4]int{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}}
	fmt.Println(rowSums(a))
}
```
**Output:**
```text
[10 26 42]
```

### 69. Column sums
```go
package main

import "fmt"

func colSums(a [3][4]int) [4]int {
	var sums [4]int
	for r := range a {
		for c := range a[r] {
			sums[c] += a[r][c]
		}
	}
	return sums
}

func main() {
	a := [3][4]int{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}}
	fmt.Println(colSums(a))
}
```
**Output:**
```text
[15 18 21 24]
```

### 70. Main diagonal sum
```go
package main

import "fmt"

func diagonalSum(a [3][3]int) int {
	sum := 0
	for i := range a {
		sum += a[i][i]
	}
	return sum
}

func main() {
	fmt.Println(diagonalSum([3][3]int{{2, 0, 1}, {0, 5, 0}, {4, 0, 3}}))
}
```
**Output:**
```text
10
```

### 71. Transpose a 3×3 matrix in place
```go
package main

import "fmt"

func transpose(a *[3][3]int) {
	n := len(*a)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			a[i][j], a[j][i] = a[j][i], a[i][j]
		}
	}
}

func main() {
	a := [3][3]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	transpose(&a)
	fmt.Println(a)
}
```
**Output:**
```text
[[1 4 7] [2 5 8] [3 6 9]]
```

### 72. Add two matrices
```go
package main

import "fmt"

func add(a, b [2][3]int) [2][3]int {
	var out [2][3]int
	for r := range a {
		for c := range a[r] {
			out[r][c] = a[r][c] + b[r][c]
		}
	}
	return out
}

func main() {
	a := [2][3]int{{1, 2, 3}, {4, 5, 6}}
	b := [2][3]int{{10, 20, 30}, {40, 50, 60}}
	fmt.Println(add(a, b))
}
```
**Output:**
```text
[[11 22 33] [44 55 66]]
```

### 73. Multiply a 2×3 matrix by a 3×2 matrix
```go
package main

import "fmt"

func multiply(a [2][3]int, b [3][2]int) [2][2]int {
	var out [2][2]int
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			sum := 0
			for k := 0; k < 3; k++ {
				sum += a[i][k] * b[k][j]
			}
			out[i][j] = sum
		}
	}
	return out
}

func main() {
	a := [2][3]int{{1, 2, 3}, {4, 5, 6}}
	b := [3][2]int{{7, 8}, {9, 10}, {11, 12}}
	fmt.Println(multiply(a, b))
}
```
**Output:**
```text
[[58 64] [139 154]]
```

### 74. Search a 3×3 matrix
```go
package main

import "fmt"

func search(a [3][3]int, target int) (int, int) {
	for r := range a {
		for c := range a[r] {
			if a[r][c] == target {
				return r, c
			}
		}
	}
	return -1, -1
}

func main() {
	a := [3][3]int{{7, 2, 9}, {4, 15, 6}, {1, 8, 3}}
	r, c := search(a, 15)
	fmt.Println(r, c)

	r, c = search(a, 100)
	fmt.Println(r, c)
}
```
**Output:**
```text
1 1
-1 -1
```

### 75. Rotate a 3×3 matrix 90° clockwise
```go
package main

import "fmt"

func rotate90(a *[3][3]int) {
	n := len(*a)

	// Step 1: transpose.
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			a[i][j], a[j][i] = a[j][i], a[i][j]
		}
	}

	// Step 2: reverse each row.
	for i := 0; i < n; i++ {
		for j := 0; j < n/2; j++ {
			a[i][j], a[i][n-1-j] = a[i][n-1-j], a[i][j]
		}
	}
}

func main() {
	a := [3][3]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	rotate90(&a)
	fmt.Println(a)
}
```
**Output:**
```text
[[7 4 1] [8 5 2] [9 6 3]]
```

---

## Part 7: Arrays, strings, bytes, and runes

### 76. String to a byte array
```go
package main

import "fmt"

func main() {
	var a [5]byte
	copy(a[:], "hello")

	fmt.Println(a)
	fmt.Println(string(a[:]))
}
```
**Output:**
```text
[104 101 108 108 111]
hello
```
`copy` copies the bytes of the string into the array-backed slice `a[:]`.

### 77. Count vowels with a lookup array
```go
package main

import "fmt"

func countVowels(s string) int {
	var isVowel [256]bool
	for _, v := range [10]byte{'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U'} {
		isVowel[v] = true
	}

	count := 0
	for i := 0; i < len(s); i++ {
		if isVowel[s[i]] {
			count++
		}
	}
	return count
}

func main() {
	fmt.Println(countVowels("Go arrays are fun"))
}
```
**Output:**
```text
6
```

### 78. Lowercase letter frequency
```go
package main

import "fmt"

func letterFrequency(s string) [26]int {
	var freq [26]int
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' {
			freq[c-'a']++
		}
	}
	return freq
}

func main() {
	freq := letterFrequency("go arrays are fun")
	for i, count := range freq {
		if count > 0 {
			fmt.Printf("%c: %d\n", rune('a'+i), count)
		}
	}
}
```
**Output:**
```text
a: 3
e: 1
f: 1
g: 1
n: 1
o: 1
r: 3
s: 1
u: 1
y: 1
```
The array `[26]int` maps each lowercase letter to its offset from `'a'`.

### 79. Reverse a rune array
```go
package main

import "fmt"

func reverseRunes(a *[5]rune) {
	for i, j := 0, len(*a)-1; i < j; i, j = i+1, j-1 {
		a[i], a[j] = a[j], a[i]
	}
}

func main() {
	a := [5]rune{'g', 'o', 'l', 'a', 'n'}
	reverseRunes(&a)
	fmt.Println(string(a[:]))
}
```
**Output:**
```text
nalog
```
The `[5]rune` array holds Unicode code points; converting `a[:]` to `string` prints the characters correctly.

### 80. Case-insensitive palindrome with a fixed rune buffer
```go
package main

import (
	"fmt"
	"unicode"
)

func isPalindrome(s string) bool {
	var letters [64]rune
	n := 0

	for _, r := range s {
		if unicode.IsLetter(r) {
			letters[n] = unicode.ToLower(r)
			n++
		}
	}

	for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
		if letters[i] != letters[j] {
			return false
		}
	}
	return true
}

func main() {
	fmt.Println(
		isPalindrome("A man, a plan, a canal: Panama"),
		isPalindrome("Go is fun"),
	)
}
```
**Output:**
```text
true false
```

### 81. Caesar cipher on a byte array
```go
package main

import "fmt"

func caesar(a *[8]byte, shift int) {
	shift = ((shift % 26) + 26) % 26

	for i, c := range a {
		switch {
		case c >= 'A' && c <= 'Z':
			a[i] = byte('A' + (int(c-'A')+shift)%26)
		case c >= 'a' && c <= 'z':
			a[i] = byte('a' + (int(c-'a')+shift)%26)
		}
	}
}

func main() {
	var a [8]byte
	copy(a[:], "Hello Go")
	caesar(&a, 3)
	fmt.Println(string(a[:]))
}
```
**Output:**
```text
Khoor Jr
```
Only ASCII letters are shifted; spaces and other bytes are left unchanged.

### 82. Uppercase a byte array in place
```go
package main

import "fmt"

func toUpper(a *[8]byte) {
	for i, c := range a {
		if c >= 'a' && c <= 'z' {
			a[i] = c - ('a' - 'A')
		}
	}
}

func main() {
	var a [8]byte
	copy(a[:], "Go Rocks")
	toUpper(&a)
	fmt.Println(string(a[:]))
}
```
**Output:**
```text
GO ROCKS
```

### 83. Count words without `strings.Fields`
```go
package main

import "fmt"

func countWords(s string) int {
	count := 0
	inWord := false

	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ' ', '\t', '\n':
			inWord = false
		default:
			if !inWord {
				inWord = true
				count++
			}
		}
	}
	return count
}

func main() {
	fmt.Println(countWords("  Go arrays are fun  "))
}
```
**Output:**
```text
4
```

### 84. Lexicographic string comparison
```go
package main

import "fmt"

func compare(a, b string) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}

	for i := 0; i < n; i++ {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}

	switch {
	case len(a) < len(b):
		return -1
	case len(a) > len(b):
		return 1
	default:
		return 0
	}
}

func main() {
	fmt.Println(
		compare("apple", "banana"),
		compare("go", "go"),
		compare("go", "golang"),
	)
}
```
**Output:**
```text
-1 0 -1
```
If all compared bytes match, the shorter string is considered smaller.

### 85. Anagram check with frequency arrays
```go
package main

import "fmt"

func isAnagram(a, b string) bool {
	if len(a) != len(b) {
		return false
	}

	var counts [26]int
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca < 'a' || ca > 'z' || cb < 'a' || cb > 'z' {
			return false
		}
		counts[ca-'a']++
		counts[cb-'a']--
	}
	return counts == [26]int{}
}

func main() {
	fmt.Println(
		isAnagram("listen", "silent"),
		isAnagram("go", "og"),
		isAnagram("go", "no"),
	)
}
```
**Output:**
```text
true true false
```
Incrementing for one string and decrementing for the other leaves an all-zero array exactly when the letters match.

---

## Part 8: Structs, pointers, slices, and practical layouts

### 86. Array of structs
```go
package main

import "fmt"

type Product struct {
	Name  string
	Price int
}

func main() {
	products := [3]Product{{"Pen", 2}, {"Book", 15}, {"Bag", 40}}

	total := 0
	best := products[0]
	for _, p := range products {
		total += p.Price
		if p.Price > best.Price {
			best = p
		}
	}

	fmt.Println(total, best.Name, best.Price)
}
```
**Output:**
```text
57 Bag 40
```

### 87. Array of pointers
```go
package main

import "fmt"

func main() {
	x, y, z := 1, 2, 3
	ptrs := [3]*int{&x, &y, &z}

	*ptrs[1] = 20
	*ptrs[2] += 7

	fmt.Println(x, y, z)
}
```
**Output:**
```text
1 20 10
```
The array holds addresses, so writing through each pointer changes the original variables.

### 88. Modify a struct array through a pointer
```go
package main

import "fmt"

type Product struct {
	Name  string
	Price int
}

func raise(products *[3]Product, percent int) {
	for i := range products {
		products[i].Price += products[i].Price * percent / 100
	}
}

func main() {
	products := [3]Product{{"Pen", 100}, {"Book", 200}, {"Bag", 50}}
	raise(&products, 10)
	fmt.Println(products)
}
```
**Output:**
```text
[{Pen 110} {Book 220} {Bag 55}]
```

### 89. Slice an array and observe aliasing
```go
package main

import "fmt"

func main() {
	a := [5]int{1, 2, 3, 4, 5}
	s := a[1:4]

	fmt.Println(s, len(s), cap(s))

	s[0] = 99
	fmt.Println(a)
}
```
**Output:**
```text
[2 3 4] 3 4
[1 99 3 4 5]
```
The slice starts at index `1` and has capacity `4` (indices `1` through `4` of the array). It shares the array's backing storage, so `s[0] = 99` changes `a[1]`.

### 90. Convert a slice to an array
```go
package main

import "fmt"

func main() {
	s := []int{1, 2, 3, 4}
	a := [4]int(s)

	a[0] = 99
	fmt.Println(a, s)
}
```
**Output:**
```text
[99 2 3 4] [1 2 3 4]
```
The slice-to-array conversion makes a copy; use `(*[4]int)(s)` if you intentionally want an array pointer that shares the slice's storage.

### 91. Sort an array by slicing it
```go
package main

import (
	"fmt"
	"sort"
)

func main() {
	a := [5]int{5, 2, 4, 1, 3}
	sort.Ints(a[:])
	fmt.Println(a)
}
```
**Output:**
```text
[1 2 3 4 5]
```

### 92. Fixed-size circular buffer
```go
package main

import "fmt"

type Ring struct {
	data [4]int
	head int
	size int
}

func (r *Ring) Push(v int) bool {
	if r.size == len(r.data) {
		return false
	}
	tail := (r.head + r.size) % len(r.data)
	r.data[tail] = v
	r.size++
	return true
}

func (r *Ring) Pop() (int, bool) {
	if r.size == 0 {
		return 0, false
	}
	v := r.data[r.head]
	r.head = (r.head + 1) % len(r.data)
	r.size--
	return v, true
}

func main() {
	var r Ring

	fmt.Println(r.Push(1))
	fmt.Println(r.Push(2))
	fmt.Println(r.Push(3))
	fmt.Println(r.Push(4))
	fmt.Println(r.Push(5)) // full: false

	v, ok := r.Pop()
	fmt.Println(v, ok)
	v, ok = r.Pop()
	fmt.Println(v, ok)

	fmt.Println(r.Push(5)) // has space again: true

	for {
		v, ok := r.Pop()
		if !ok {
			break
		}
		fmt.Println(v, ok)
	}
}
```
**Output:**
```text
true
true
true
true
false
1 true
2 true
true
3 true
4 true
5 true
```
A fixed array plus `head` and `size` fields gives queue behavior without allocating a new backing array.

### 93. Fixed-size stack
```go
package main

import "fmt"

type Stack struct {
	data [5]int
	top  int
}

func (s *Stack) Push(v int) bool {
	if s.top == len(s.data) {
		return false
	}
	s.data[s.top] = v
	s.top++
	return true
}

func (s *Stack) Pop() (int, bool) {
	if s.top == 0 {
		return 0, false
	}
	s.top--
	return s.data[s.top], true
}

func main() {
	var s Stack
	s.Push(10)
	s.Push(20)
	s.Push(30)

	v, ok := s.Pop()
	fmt.Println(v, ok)

	for {
		v, ok := s.Pop()
		fmt.Println(v, ok)
		if !ok {
			break
		}
	}
}
```
**Output:**
```text
30 true
20 true
10 true
0 false
```

### 94. Return a pointer to a local array
```go
package main

import "fmt"

func newCounter() *[3]int {
	counts := [3]int{}
	counts[0] = 1
	return &counts
}

func main() {
	c := newCounter()
	c[0] += 10
	c[2] = 7

	// This is safe in Go: the compiler sees that &counts escapes the function
	// and allocates the array on the heap instead of the stack.
	fmt.Println(*c)
}
```
**Output:**
```text
[11 0 7]
```

### 95. Generic sum using array-to-slice conversion
```go
package main

import "fmt"

type Number interface {
	~int | ~float64
}

func sum[T Number](values []T) T {
	var total T
	for _, v := range values {
		total += v
	}
	return total
}

func main() {
	a := [4]int{1, 2, 3, 4}
	b := [3]float64{1.5, 2.5, 3.0}

	fmt.Println(sum(a[:]), sum(b[:]))
}
```
**Output:**
```text
10 7
```
The generic helper works with any slice; `a[:]` and `b[:]` expose the arrays as slices without copying their elements.

---

## Part 9: Challenge problems

### 96. Sieve of Eratosthenes with a fixed array
```go
package main

import "fmt"

func main() {
	const limit = 30
	var composite [limit + 1]bool

	for i := 2; i*i <= limit; i++ {
		if !composite[i] {
			for j := i * i; j <= limit; j += i {
				composite[j] = true
			}
		}
	}

	var primes [10]int
	count := 0
	for i := 2; i <= limit; i++ {
		if !composite[i] {
			primes[count] = i
			count++
		}
	}

	fmt.Println(primes[:count])
}
```
**Output:**
```text
[2 3 5 7 11 13 17 19 23 29]
```
There are exactly 10 primes less than or equal to 30, so `[10]int` is large enough.

### 97. Maximum sum sliding window
```go
package main

import "fmt"

func maxWindowSum(a [8]int, k int) (int, bool) {
	if k <= 0 || k > len(a) {
		return 0, false
	}

	sum := 0
	for i := 0; i < k; i++ {
		sum += a[i]
	}
	best := sum

	for i := k; i < len(a); i++ {
		sum += a[i] - a[i-k]
		if sum > best {
			best = sum
		}
	}
	return best, true
}

func main() {
	sum, ok := maxWindowSum([8]int{2, 1, 5, 1, 3, 2, 8, 4}, 3)
	fmt.Println(sum, ok)
}
```
**Output:**
```text
14 true
```
Each slide adds the new right element and subtracts the element that left the window, so the whole scan is O(n).

### 98. Maximum subarray sum (Kadane's algorithm)
```go
package main

import "fmt"

func maxSubarraySum(a [9]int) int {
	current := a[0]
	best := a[0]

	for i := 1; i < len(a); i++ {
		if current < 0 {
			current = a[i]
		} else {
			current += a[i]
		}
		if current > best {
			best = current
		}
	}
	return best
}

func main() {
	fmt.Println(maxSubarraySum([9]int{-2, 1, -3, 4, -1, 2, 1, -5, 4}))
}
```
**Output:**
```text
6
```
The maximum-sum subarray is `[4, -1, 2, 1]`.

### 99. Validate a Sudoku row
```go
package main

import "fmt"

func validRow(row [9]int) bool {
	var seen [10]bool
	for _, v := range row {
		if v < 1 || v > 9 || seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}

func main() {
	fmt.Println(
		validRow([9]int{5, 3, 4, 6, 7, 8, 9, 1, 2}),
		validRow([9]int{5, 3, 4, 6, 7, 8, 9, 1, 1}),
		validRow([9]int{5, 3, 4, 6, 7, 8, 9, 1, 10}),
	)
}
```
**Output:**
```text
true false false
```

### 100. Spiral traversal of a matrix
```go
package main

import "fmt"

func spiral(a [3][4]int) {
	top, bottom := 0, len(a)-1
	left, right := 0, len(a[0])-1

	first := true
	printValue := func(v int) {
		if !first {
			fmt.Print(" ")
		}
		fmt.Print(v)
		first = false
	}

	for top <= bottom && left <= right {
		for c := left; c <= right; c++ {
			printValue(a[top][c])
		}
		top++

		for r := top; r <= bottom; r++ {
			printValue(a[r][right])
		}
		right--

		if top <= bottom {
			for c := right; c >= left; c-- {
				printValue(a[bottom][c])
			}
			bottom--
		}

		if left <= right {
			for r := bottom; r >= top; r-- {
				printValue(a[r][left])
			}
			left++
		}
	}
	fmt.Println()
}

func main() {
	a := [3][4]int{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}}
	spiral(a)
}
```
**Output:**
```text
1 2 3 4 8 12 11 10 9 5 6 7
```
The four boundaries shrink after each pass: top row, right column, bottom row, then left column.
