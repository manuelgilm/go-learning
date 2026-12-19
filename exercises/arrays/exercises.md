# 30 Go Array Exercises

This collection is designed to take you from the basics of Go arrays to confident, practical use of fixed-size arrays. The exercises focus on real Go arrays (`[N]T`), including their fixed length, value semantics, comparability, pointers, multidimensional forms, and interaction with slices and strings.

Some exercises intentionally use a slice view such as `a[:]` (for example, to sort an array) or convert a slice to an array. That is part of learning how arrays work in real Go programs.

## How to use this file

1. Solve the exercises in order; each section builds on the previous one.
2. Put each solution in its own file or subdirectory and run it with `go run`.
3. Try to predict the output before running your program.
4. Check `solutions.md` only after making a serious attempt. Each solution there is a complete, runnable program.

## Key facts to remember

- An array has a **fixed length** set at compile time, and the length is part of its type: `[3]int` and `[4]int` are different types.
- Arrays are **values**. Assigning an array or passing it to a function copies all of its elements.
- To let a function mutate an array, pass a pointer to it: `*[N]T`.
- Arrays whose element type is comparable can be compared with `==` and `!=`.
- You can take a slice of an array with `a[low:high]`; the slice shares the array's backing storage unless copied.
- In Go 1.20+, you can convert a slice to an array with `[N]T(slice)` (or `*[N]T(slice)` for a pointer view).
- Remember that `range` over an array copies the array (and the range variable is a copy of each element).

---

## Part 1: Array basics and literals (1–10)

### 1. Zero-value array
**Level:** Beginner  
**Task:** Declare an array of five `int` elements without initializing it, then print the whole array. What value does every element have?  
**Expected output:**
```text
[0 0 0 0 0]
```

### 2. Explicit array literal
**Level:** Beginner  
**Task:** Create an array of four strings using an explicit array literal with the values `"Go"`, `"arrays"`, `"are"`, and `"fixed"`. Print the array.  
**Expected output:**
```text
[Go arrays are fixed]
```

### 3. Ellipsis array literal
**Level:** Beginner  
**Task:** Create an integer array with `[...]int{10, 20, 30, 40}`. Print the array and its length.  
**Expected output:**
```text
[10 20 30 40] 4
```

### 4. Keyed array literal
**Level:** Beginner  
**Task:** Create a `[5]int` using keyed elements so that indices `0`, `2`, and `4` contain `7`, `9`, and `11` respectively. Print the array.  
**Expected output:**
```text
[7 0 9 0 11]
```

### 5. Assign and update elements
**Level:** Beginner  
**Task:** Declare a `[4]int`, fill it with the numbers `1` through `4` using a loop, then change the element at index `2` to `99`. Print the array.  
**Expected output:**
```text
[1 2 99 4]
```

### 6. Length, first, and last
**Level:** Beginner  
**Task:** Given `a := [6]int{3, 1, 4, 1, 5, 9}`, print its length, its first element, and its last element using `len(a)`.  
**Expected output:**
```text
6 3 9
```

### 7. Iterate with a classic `for` loop
**Level:** Beginner  
**Task:** Given `a := [4]string{"zero", "one", "two", "three"}`, print each index and value on its own line using a classic `for` loop.  
**Expected output:**
```text
0: zero
1: one
2: two
3: three
```

### 8. Iterate with `range`
**Level:** Beginner  
**Task:** Given `a := [5]int{2, 4, 6, 8, 10}`, use `range` to compute and print the sum of all elements.  
**Expected output:**
```text
30
```

### 9. Length is part of the type
**Level:** Beginner  
**Task:** Create `a := [3]int{1, 2, 3}` and `b := [4]int{1, 2, 3, 4}`. Print the type of each with `%T`. Then add a commented-out line showing that `a = b` is invalid, and explain why in a comment.  
**Expected output:**
```text
a: [3]int, b: [4]int
```

### 10. Constant length expression
**Level:** Beginner  
**Task:** Declare `const n = 4`, create `var a [n]int`, fill it with the squares of its indices, and print it.  
**Expected output:**
```text
[0 1 4 9]
```

---

## Part 2: Value semantics, pointers, and equality (11–20)

### 11. Copying an array
**Level:** Beginner  
**Task:** Create `a := [3]int{1, 2, 3}` and copy it with `b := a`. Change `b[0]` to `99` and print both arrays.  
**Expected output:**
```text
[1 2 3] [99 2 3]
```

### 12. Passing an array by value
**Level:** Beginner  
**Task:** Write a function `modify(a [3]int)` that sets `a[0] = 99`. Call it with `[3]int{1, 2, 3}` and print the caller's array. Explain why it did not change.  
**Expected output:**
```text
[1 2 3]
```

### 13. Mutating through a pointer to an array
**Level:** Beginner  
**Task:** Write `modify(a *[3]int)` that sets the first element to `99`. Call it with `&a` and print the modified array.  
**Expected output:**
```text
[99 2 3]
```

### 14. Return an array from a function
**Level:** Beginner  
**Task:** Write `squares() [5]int` that returns an array containing the squares of `0` through `4`. Print the returned array.  
**Expected output:**
```text
[0 1 4 9 16]
```

### 15. Compare arrays with `==` and `!=`
**Level:** Beginner  
**Task:** Create `a := [4]int{1, 2, 3, 4}`, `b := [4]int{1, 2, 3, 4}`, and `c := [4]int{1, 2, 3, 5}`. Print `a == b`, `a == c`, and `a != c`.  
**Expected output:**
```text
true false true
```

### 16. Find the first mismatch
**Level:** Beginner  
**Task:** Write `firstMismatch(a, b [4]int) int` that returns the first index where two arrays differ, or `-1` if they are equal. Test it with `[4]int{1, 2, 3, 4}` and `[4]int{1, 2, 9, 4}`, and also with two equal arrays.  
**Expected output:**
```text
2 -1
```

### 17. Indexing a pointer to an array
**Level:** Beginner  
**Task:** Create `a := [3]int{10, 20, 30}` and `p := &a`. Set `p[0] = 1` and `(*p)[1] = 2`. Print `a`, `len(p)`, and `p[2]`.  
**Expected output:**
```text
[1 2 30] 3 30
```

### 18. The range variable is a copy
**Level:** Beginner  
**Task:** Write a function that accepts `[4]int` and runs `for _, v := range a { v = 0 }`, then prints the local array. Call it with `[4]int{1, 2, 3, 4}`, print the caller's array, and finally set every element of the caller's array to `0` correctly using an index loop.  
**Expected output:**
```text
range variable changed, array: [1 2 3 4]
caller: [1 2 3 4]
zeroed: [0 0 0 0]
```

### 19. Array as a map key
**Level:** Beginner  
**Task:** Given `pairs := [6][2]int{{1, 2}, {3, 4}, {1, 2}, {5, 6}, {3, 4}, {1, 2}}`, use a `map[[2]int]int` to count how many times each pair occurs. Print the counts for `[1 2]`, `[3 4]`, and `[5 6]`.  
**Expected output:**
```text
3 2 1
```

### 20. Swap two whole arrays
**Level:** Beginner  
**Task:** Write `swap(a, b *[3]int)` that swaps the complete contents of two arrays. Call it with `a := [3]int{1, 2, 3}` and `b := [3]int{7, 8, 9}`, then print both arrays.  
**Expected output:**
```text
[7 8 9] [1 2 3]
```

---

## Part 3: Core algorithms (21–26)

### 21. Aggregate stats in one pass
**Level:** Intermediate  
**Task:** For `a := [5]int{1, 2, 3, 4, 5}`, compute sum, min, max, and length in one pass and print them separated by spaces.  
**Expected output:**
```text
15 1 5 5
```

### 22. Reverse an array in place
**Level:** Intermediate  
**Task:** Write `reverse(a *[5]int)` and reverse `[5]int{1, 2, 3, 4, 5}` in place. Print the array.  
**Expected output:**
```text
[5 4 3 2 1]
```

### 23. Rotate left in place
**Level:** Intermediate  
**Task:** Rotate `[6]int{1, 2, 3, 4, 5, 6}` left by `2` positions in place and print it.  
**Expected output:**
```text
[3 4 5 6 1 2]
```

### 24. Compact duplicates in place
**Level:** Intermediate  
**Task:** Compact unique values from sorted `[8]int{1, 1, 2, 2, 2, 3, 4, 4}` into the beginning of the array. Print the unique prefix and count.  
**Expected output:**
```text
[1 2 3 4] 4
```

### 25. Linear search and count
**Level:** Intermediate  
**Task:** For `a := [8]int{1, 2, 1, 3, 1, 4, 2, 1}`, find the first index of target `1` and count its occurrences. Print `index count`.  
**Expected output:**
```text
0 4
```

### 26. Binary search
**Level:** Intermediate  
**Task:** Write `binarySearch(a [8]int, target int) int` for sorted arrays. Test sorted `[8]int{-5, -1, 0, 3, 7, 9, 12, 20}` with `9` and `8`, printing both results.  
**Expected output:**
```text
5 -1
```

## Part 4: Structs, matrices, and interop (27–29)

### 27. Sort an array of structs
**Level:** Advanced  
**Task:** Define `Person{Name string; Age int}`. Sort `[3]Person{{"Ana", 31}, {"Luis", 25}, {"Mia", 29}}` by age using `sort.Slice(p[:], ...)` and print it.  
**Expected output:**
```text
[{Luis 25} {Mia 29} {Ana 31}]
```

### 28. Transpose a 3x3 matrix
**Level:** Advanced  
**Task:** Transpose `[3][3]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}` in place and print it.  
**Expected output:**
```text
[[1 4 7] [2 5 8] [3 6 9]]
```

### 29. Array-slice interop and copying
**Level:** Advanced  
**Task:** Create `a := [5]int{1, 2, 3, 4, 5}`, slice `s := a[1:4]`, set `s[0] = 99`, and print `a`, `len(s)`, `cap(s)`. Then copy `[4]int{10, 20, 30, 40}` into `c`, set `c[0] = 1`, and print the original and copy.  
**Expected output:**
```text
[1 99 3 4 5] 3 4
[10 20 30 40] [1 20 30 40]
```

## Part 5: Capstone (30)

### 30. Fixed-size circular buffer capstone
**Level:** Advanced  
**Task:** Implement `Ring{data [4]int; head, size int}` with `Push(v int) bool` and `Pop() (int, bool)`. Push `1..4`, try pushing `5` (false), pop twice (1, 2), push `5` (true), then pop remaining values `3, 4, 5`. Print all results on one line.  
**Expected output:**
```text
false 1 2 true 3 4 5
```
