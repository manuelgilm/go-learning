# 100 Go Array Exercises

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

## Part 3: Core traversal algorithms (21–35)

### 21. Sum of elements
**Level:** Beginner  
**Task:** Write `sum(a [5]int) int` and test it with `[5]int{2, 4, 6, 8, 10}`. Print the result.  
**Expected output:**
```text
30
```

### 22. Average of elements
**Level:** Beginner  
**Task:** Write a program that computes the average of `[5]int{8, 12, 16, 20, 24}` as a `float64` and prints it with two decimal places.  
**Expected output:**
```text
16.00
```

### 23. Minimum and maximum in one pass
**Level:** Beginner  
**Task:** Write `minMax(a [7]int) (int, int)` returning the minimum and maximum values from a single pass. Test it with `[7]int{4, -2, 9, 0, 7, 3, 1}`.  
**Expected output:**
```text
-2 9
```

### 24. Count positive, negative, and zero
**Level:** Beginner  
**Task:** Count how many elements are positive, negative, and zero in `[8]int{3, -1, 0, 5, -7, 0, 8, 2}`. Print the three counts in that order.  
**Expected output:**
```text
4 2 2
```

### 25. Reverse an array in place
**Level:** Beginner  
**Task:** Write `reverse(a *[6]int)` that reverses `[6]int{1, 2, 3, 4, 5, 6}` in place using two pointers/indices. Print the array.  
**Expected output:**
```text
[6 5 4 3 2 1]
```

### 26. Linear search
**Level:** Beginner  
**Task:** Write `linearSearch(a [6]int, target int) int` that returns the index of the first matching element or `-1`. Test with `[6]int{10, 20, 30, 40, 50, 60}` searching for `40` and `99`.  
**Expected output:**
```text
3 -1
```

### 27. Count occurrences of a target
**Level:** Beginner  
**Task:** Write `countTarget(a [8]int, target int) int` and count how many times `1` occurs in `[8]int{1, 2, 1, 3, 1, 4, 2, 1}`.  
**Expected output:**
```text
4
```

### 28. Second largest distinct value
**Level:** Beginner  
**Task:** Write `secondLargest(a [6]int) (int, bool)` that returns the second largest distinct value. The boolean is `false` if no second distinct value exists. Test with `[6]int{10, 5, 8, 20, 20, 15}` and with an array whose elements are all equal.  
**Expected output:**
```text
15 true
0 false
```

### 29. Compact duplicates in a sorted array
**Level:** Intermediate  
**Task:** Given the sorted array `[8]int{1, 1, 2, 2, 2, 3, 4, 4}`, compact the unique values into the beginning of the same array and return the count of unique values. Print the unique prefix and the count.  
**Expected output:**
```text
[1 2 3 4] 4
```

### 30. Rotate left in place
**Level:** Intermediate  
**Task:** Write `rotateLeft(a *[6]int, k int)` that rotates `[6]int{1, 2, 3, 4, 5, 6}` left by `2` positions in place. Print the array.  
**Expected output:**
```text
[3 4 5 6 1 2]
```

### 31. Rotate right in place
**Level:** Intermediate  
**Task:** Write `rotateRight(a *[6]int, k int)` that rotates `[6]int{1, 2, 3, 4, 5, 6}` right by `2` positions in place. Print the array.  
**Expected output:**
```text
[5 6 1 2 3 4]
```

### 32. Move zeroes to the end
**Level:** Intermediate  
**Task:** Write `moveZeroes(a *[7]int)` that moves all zeroes to the end of `[7]int{0, 1, 0, 3, 12, 0, 5}` while preserving the order of non-zero elements. Do it in place.  
**Expected output:**
```text
[1 3 12 5 0 0 0]
```

### 33. Evens before odds (stable partition)
**Level:** Intermediate  
**Task:** Write `evensThenOdds(a *[8]int)` that rearranges `[8]int{1, 2, 3, 4, 5, 6, 7, 8}` so all even numbers come first, followed by all odd numbers, preserving relative order within each group.  
**Expected output:**
```text
[2 4 6 8 1 3 5 7]
```

### 34. Digit frequency with a fixed array
**Level:** Intermediate  
**Task:** Count the frequency of each digit `0`–`9` in `[12]int{1, 2, 2, 9, 0, 3, 2, 9, 9, 1, 4, 2}` using `[10]int`. Print only digits with a non-zero count, in ascending digit order, as `digit: count`.  
**Expected output:**
```text
0: 1
1: 2
2: 4
3: 1
4: 1
9: 3
```

### 35. Array palindrome check
**Level:** Beginner  
**Task:** Write `isPalindrome(a [7]int) bool` and test it with `[7]int{1, 2, 3, 4, 3, 2, 1}` and `[7]int{1, 2, 3, 4, 5, 6, 7}`. Print both results.  
**Expected output:**
```text
true false
```

---

## Part 4: Transformations, filtering, and aggregates (36–50)

### 36. Double every element
**Level:** Beginner  
**Task:** Write `double(a [5]int) [5]int` returning a new array where each element is doubled. Print the original and transformed arrays for `[5]int{1, 2, 3, 4, 5}`.  
**Expected output:**
```text
[1 2 3 4 5] [2 4 6 8 10]
```

### 37. Filter even numbers
**Level:** Beginner  
**Task:** Write `filterEvens(a [8]int) ([8]int, int)` returning a new array containing the even values and the number of valid elements. Test with `[8]int{1, 2, 3, 4, 5, 6, 7, 8}`, printing the used prefix and count.  
**Expected output:**
```text
[2 4 6 8] 4
```

### 38. Clamp values to a range
**Level:** Beginner  
**Task:** Write `clamp(a [6]int, lo, hi int) [6]int` that replaces values below `lo` with `lo` and values above `hi` with `hi`. Test with `[6]int{-5, 0, 5, 10, 15, 20}`, `lo = 0`, `hi = 10`.  
**Expected output:**
```text
[0 0 5 10 10 10]
```

### 39. Running sum
**Level:** Beginner  
**Task:** Write `runningSum(a [6]int) [6]int` where element `i` of the result is the sum of `a[0]` through `a[i]`. Test with `[6]int{1, 2, 3, 4, 5, 6}`.  
**Expected output:**
```text
[1 3 6 10 15 21]
```

### 40. Adjacent differences
**Level:** Beginner  
**Task:** Write `differences(a [6]int) [5]int` where `out[i] = a[i+1] - a[i]`. Test with `[6]int{3, 5, 2, 10, 4, 4}`.  
**Expected output:**
```text
[2 -3 8 -6 0]
```

### 41. Map numbers to signs
**Level:** Beginner  
**Task:** Write `signs(a [7]int) [7]int` that maps each positive number to `1`, each negative number to `-1`, and zero to `0`. Test with `[7]int{-3, 0, 5, -1, 8, 0, 2}`.  
**Expected output:**
```text
[-1 0 1 -1 1 0 1]
```

### 42. Count values greater than a threshold
**Level:** Beginner  
**Task:** Write `countGreater(a [7]int, threshold int) int` and count values strictly greater than `10` in `[7]int{10, 3, 25, 7, 18, 2, 30}`.  
**Expected output:**
```text
3
```

### 43. Find all matching indices
**Level:** Beginner  
**Task:** Write `findAll(a [8]int, target int) ([8]int, int)` that stores every index where `target` occurs in a new array and returns it along with the count. Test with `[8]int{4, 2, 4, 7, 4, 1, 4, 9}` and target `4`.  
**Expected output:**
```text
[0 2 4 6] 4
```

### 44. Merge two sorted arrays
**Level:** Intermediate  
**Task:** Write `mergeSorted(a [3]int, b [4]int) [7]int` that merges two sorted arrays into a new sorted `[7]int`. Test with `[3]int{1, 4, 9}` and `[4]int{2, 3, 10, 12}`.  
**Expected output:**
```text
[1 2 3 4 9 10 12]
```

### 45. Even-index and odd-index sums
**Level:** Beginner  
**Task:** Compute the sum of elements at even indices separately from elements at odd indices in `[7]int{10, 20, 30, 40, 50, 60, 70}`. Print the even-index sum followed by the odd-index sum.  
**Expected output:**
```text
160 120
```

### 46. Replace all occurrences in place
**Level:** Beginner  
**Task:** Write `replace(a *[8]int, old, newVal int) int` that replaces every occurrence of `old` with `newVal` in place and returns how many replacements were made. Test with `[8]int{1, 3, 2, 3, 5, 3, 0, 3}`, replacing `3` with `9`. Print the array and count.  
**Expected output:**
```text
[1 9 2 9 5 9 0 9] 4
```

### 47. Unique elements in first-seen order
**Level:** Intermediate  
**Task:** Write `unique(a [9]int) ([9]int, int)` that returns the unique values in the order they first appear, plus the number of unique values. Do not use a map. Test with `[9]int{3, 1, 3, 2, 1, 5, 2, 7, 7}`.  
**Expected output:**
```text
[3 1 2 5 7] 5
```

### 48. Product of non-zero elements
**Level:** Beginner  
**Task:** Write `productNonZero(a [6]int) int` that multiplies all non-zero elements. Return `1` if every element is zero. Test with `[6]int{2, 0, 3, -1, 4, 0}`.  
**Expected output:**
```text
-24
```

### 49. Normalize to the range [0, 1]
**Level:** Intermediate  
**Task:** Write `normalize(a [5]float64) [5]float64` using `(v - min) / (max - min)`. If all values are equal, return an all-zero array. Print the normalized result for `[5]float64{10, 20, 30, 40, 50}` with two decimal places.  
**Expected output:**
```text
[0.00 0.25 0.50 0.75 1.00]
```

### 50. `all` and `any` predicates
**Level:** Beginner  
**Task:** Write `allPositive(a [6]int) bool` and `anyNegative(a [6]int) bool`. Test both with `[6]int{2, 4, 6, 8, 10, 12}` and `[6]int{2, -4, 6, 8, -10, 12}`, printing the four booleans in the order: allPositive(first), allPositive(second), anyNegative(first), anyNegative(second).  
**Expected output:**
```text
true false false true
```

---

## Part 5: Searching and sorting (51–65)

### 51. Iterative binary search
**Level:** Intermediate  
**Task:** Write `binarySearch(a [8]int, target int) int` for a sorted array, returning the index of `target` or `-1`. Test sorted `[8]int{-5, -1, 0, 3, 7, 9, 12, 20}` with targets `9` and `8`.  
**Expected output:**
```text
5 -1
```

### 52. Lower bound
**Level:** Intermediate  
**Task:** Write `lowerBound(a [8]int, target int) int` that returns the first index where an element is greater than or equal to `target` (or `len(a)` if none). Test `[8]int{1, 2, 2, 2, 4, 5, 7, 9}` with targets `2`, `3`, and `10`.  
**Expected output:**
```text
1 4 8
```

### 53. Upper bound
**Level:** Intermediate  
**Task:** Write `upperBound(a [8]int, target int) int` that returns the first index where an element is strictly greater than `target` (or `len(a)` if none). Test `[8]int{1, 2, 2, 2, 4, 5, 7, 9}` with targets `2`, `3`, and `9`.  
**Expected output:**
```text
4 4 8
```

### 54. Count occurrences in a sorted array
**Level:** Intermediate  
**Task:** Write `countInSorted(a [8]int, target int) int` using binary search rather than a linear scan. Test `[8]int{1, 2, 2, 2, 4, 5, 7, 9}` with targets `2`, `5`, and `6`.  
**Expected output:**
```text
3 1 0
```

### 55. Bubble sort in place
**Level:** Intermediate  
**Task:** Write `bubbleSort(a *[6]int)` to sort an array in ascending order using bubble sort. Add an early-exit flag when a pass makes no swaps. Test with `[6]int{5, 1, 4, 2, 8, 3}`.  
**Expected output:**
```text
[1 2 3 4 5 8]
```

### 56. Selection sort in place
**Level:** Intermediate  
**Task:** Write `selectionSort(a *[6]int)` to sort an array in ascending order using selection sort. Test with `[6]int{29, 10, 14, 37, 13, 10}`.  
**Expected output:**
```text
[10 10 13 14 29 37]
```

### 57. Insertion sort in place
**Level:** Intermediate  
**Task:** Write `insertionSort(a *[6]int)` to sort an array in ascending order using insertion sort. Test with `[6]int{12, 11, 13, 5, 6, 7}`.  
**Expected output:**
```text
[5 6 7 11 12 13]
```

### 58. Sort descending with `sort.Slice`
**Level:** Intermediate  
**Task:** Sort `[7]int{3, 1, 4, 1, 5, 9, 2}` in descending order using `sort.Slice(a[:], ...)`. Print the array.  
**Expected output:**
```text
[9 5 4 3 2 1 1]
```

### 59. Sort an array of structs
**Level:** Intermediate  
**Task:** Define `type Person struct { Name string; Age int }`. Sort `[3]Person{{"Ana", 31}, {"Luis", 25}, {"Mia", 31}}` by age ascending, breaking ties by name ascending, using `sort.Slice`. Print the sorted array.  
**Expected output:**
```text
[{Luis 25} {Ana 31} {Mia 31}]
```

### 60. Check whether an array is sorted
**Level:** Beginner  
**Task:** Write `isSorted(a [6]int) bool` that reports whether the array is in non-decreasing order. Test with `[6]int{1, 2, 2, 5, 7, 9}` and `[6]int{1, 3, 2, 4, 5, 6}`.  
**Expected output:**
```text
true false
```

### 61. First duplicate value's index
**Level:** Intermediate  
**Task:** Write `firstDuplicate(a [7]int) int` that returns the index of the first element that has already appeared earlier, or `-1` if all elements are distinct. Test with `[7]int{4, 7, 1, 7, 4, 9, 1}` and `[7]int{1, 2, 3, 4, 5, 6, 7}`.  
**Expected output:**
```text
3 -1
```

### 62. Find the missing number
**Level:** Intermediate  
**Task:** A `[9]int` contains the numbers `1` through `10` with exactly one number missing and no duplicates. Write `missingNumber(a [9]int) int` using the arithmetic-series formula. Test with `[9]int{1, 2, 3, 5, 6, 7, 8, 9, 10}`.  
**Expected output:**
```text
4
```

### 63. Majority element
**Level:** Advanced  
**Task:** Write `majority(a [9]int) (int, bool)` that returns the majority element (appearing more than `len(a)/2` times) using the Boyer–Moore voting algorithm, or `(0, false)` if none exists. Test with `[9]int{2, 2, 1, 2, 3, 2, 2, 4, 2}` and `[9]int{1, 2, 2, 3, 2, 1, 1, 3, 1}`. Print each result as `value bool`.  
**Expected output:**
```text
2 true
0 false
```

### 64. Two-sum on a sorted array
**Level:** Intermediate  
**Task:** Write `twoSumSorted(a [7]int, target int) (int, int, bool)` that finds two indices `i < j` such that `a[i] + a[j] == target` using two pointers. Test `[7]int{1, 2, 4, 7, 11, 15, 20}` with target `13` and target `100`. Print `i j ok`.  
**Expected output:**
```text
1 4 true
-1 -1 false
```

### 65. Counting sort for digits
**Level:** Intermediate  
**Task:** Write `countingSort(a [10]int) [10]int` for values from `0` to `9`, returning a new sorted array. Test with `[10]int{4, 2, 2, 8, 3, 3, 1, 0, 9, 2}`.  
**Expected output:**
```text
[0 1 2 2 2 3 3 4 8 9]
```

---

## Part 6: Two-dimensional arrays and matrices (66–75)

### 66. Fill a 2×3 grid
**Level:** Beginner  
**Task:** Declare `var grid [2][3]int`, fill it so that each cell equals `row*10 + col`, and print each row on its own line.  
**Expected output:**
```text
[0 1 2]
[10 11 12]
```

### 67. Sum a 3×3 matrix
**Level:** Beginner  
**Task:** Compute and print the sum of all elements in `[3][3]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}`.  
**Expected output:**
```text
45
```

### 68. Row sums
**Level:** Beginner  
**Task:** Write `rowSums(a [3][4]int) [3]int` and test it with `[3][4]int{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}}`. Print the result.  
**Expected output:**
```text
[10 26 42]
```

### 69. Column sums
**Level:** Beginner  
**Task:** Write `colSums(a [3][4]int) [4]int` and test it with `[3][4]int{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}}`. Print the result.  
**Expected output:**
```text
[15 18 21 24]
```

### 70. Main diagonal sum
**Level:** Beginner  
**Task:** Write `diagonalSum(a [3][3]int) int` that sums the main diagonal. Test with `[3][3]int{{2, 0, 1}, {0, 5, 0}, {4, 0, 3}}`.  
**Expected output:**
```text
10
```

### 71. Transpose a 3×3 matrix in place
**Level:** Intermediate  
**Task:** Write `transpose(a *[3][3]int)` that transposes `[3][3]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}` in place. Print the result.  
**Expected output:**
```text
[[1 4 7] [2 5 8] [3 6 9]]
```

### 72. Add two matrices
**Level:** Beginner  
**Task:** Write `add(a, b [2][3]int) [2][3]int`. Test with `a := [2][3]int{{1, 2, 3}, {4, 5, 6}}` and `b := [2][3]int{{10, 20, 30}, {40, 50, 60}}`.  
**Expected output:**
```text
[[11 22 33] [44 55 66]]
```

### 73. Multiply a 2×3 matrix by a 3×2 matrix
**Level:** Intermediate  
**Task:** Write `multiply(a [2][3]int, b [3][2]int) [2][2]int`. Test with `a := [2][3]int{{1, 2, 3}, {4, 5, 6}}` and `b := [3][2]int{{7, 8}, {9, 10}, {11, 12}}`.  
**Expected output:**
```text
[[58 64] [139 154]]
```

### 74. Search a 3×3 matrix
**Level:** Beginner  
**Task:** Write `search(a [3][3]int, target int) (int, int)` that returns the row and column of the first occurrence of `target`, or `(-1, -1)` if absent. Test with `[3][3]int{{7, 2, 9}, {4, 15, 6}, {1, 8, 3}}` searching for `15` and `100`. Print both results.  
**Expected output:**
```text
1 1
-1 -1
```

### 75. Rotate a 3×3 matrix 90° clockwise
**Level:** Advanced  
**Task:** Write `rotate90(a *[3][3]int)` that rotates `[3][3]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}` 90 degrees clockwise in place (transpose, then reverse each row). Print the result.  
**Expected output:**
```text
[[7 4 1] [8 5 2] [9 6 3]]
```

---

## Part 7: Arrays, strings, bytes, and runes (76–85)

### 76. String to a byte array
**Level:** Beginner  
**Task:** Copy `"hello"` into `var a [5]byte` using `copy(a[:], "hello")`. Print the byte values, then print the array converted back to a string with `string(a[:])`.  
**Expected output:**
```text
[104 101 108 108 111]
hello
```

### 77. Count vowels with a lookup array
**Level:** Beginner  
**Task:** Write `countVowels(s string) int` that uses a `[256]bool` lookup table for `a, e, i, o, u` in both cases. Test with `"Go arrays are fun"`.  
**Expected output:**
```text
6
```

### 78. Lowercase letter frequency
**Level:** Intermediate  
**Task:** Write `letterFrequency(s string) [26]int` that counts lowercase ASCII letters. Test with `"go arrays are fun"` and print each letter with a non-zero count as `letter: count` in alphabetical order.  
**Expected output:**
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

### 79. Reverse a rune array
**Level:** Beginner  
**Task:** Write `reverseRunes(a *[5]rune)` and reverse `[5]rune{'g', 'o', 'l', 'a', 'n'}` in place. Print the result as a string.  
**Expected output:**
```text
nalog
```

### 80. Case-insensitive palindrome with a fixed rune buffer
**Level:** Advanced  
**Task:** Write `isPalindrome(s string) bool` that ignores non-letters and letter case, copying letters into a `[64]rune` buffer (assume at most 64 letters). Use `unicode.IsLetter` and `unicode.ToLower`. Test with `"A man, a plan, a canal: Panama"` and `"Go is fun"`.  
**Expected output:**
```text
true false
```

### 81. Caesar cipher on a byte array
**Level:** Intermediate  
**Task:** Write `caesar(a *[8]byte, shift int)` that shifts ASCII letters by `shift` positions (wrapping within `a`–`z` or `A`–`Z`) and leaves other bytes unchanged. Copy `"Hello Go"` into a `[8]byte` array, apply shift `3`, and print the decoded string.  
**Expected output:**
```text
Khoor Jr
```

### 82. Uppercase a byte array in place
**Level:** Beginner  
**Task:** Write `toUpper(a *[8]byte)` that converts lowercase ASCII letters to uppercase in place. Copy `"Go Rocks"` into a `[8]byte`, call the function, and print the resulting string.  
**Expected output:**
```text
GO ROCKS
```

### 83. Count words without `strings.Fields`
**Level:** Intermediate  
**Task:** Write `countWords(s string) int` that counts space-separated words, treating spaces, tabs, and newlines as separators and ignoring leading/trailing/repeated separators. Test with `"  Go arrays are fun  "`.  
**Expected output:**
```text
4
```

### 84. Lexicographic string comparison
**Level:** Intermediate  
**Task:** Write `compare(a, b string) int` returning `-1` if `a < b`, `1` if `a > b`, and `0` if equal, comparing byte by byte without using `strings.Compare`. Test with `("apple", "banana")`, `("go", "go")`, and `("go", "golang")`; print the three results.  
**Expected output:**
```text
-1 0 -1
```

### 85. Anagram check with frequency arrays
**Level:** Intermediate  
**Task:** Write `isAnagram(a, b string) bool` for lowercase ASCII letters using `[26]int` frequency arrays. Test with `("listen", "silent")`, `("go", "og")`, and `("go", "no")`; print the three results.  
**Expected output:**
```text
true true false
```

---

## Part 8: Structs, pointers, slices, and practical layouts (86–95)

### 86. Array of structs
**Level:** Beginner  
**Task:** Define `type Product struct { Name string; Price int }`. Create `[3]Product{{"Pen", 2}, {"Book", 15}, {"Bag", 40}}`. Print the total price and the name and price of the most expensive product.  
**Expected output:**
```text
57 Bag 40
```

### 87. Array of pointers
**Level:** Beginner  
**Task:** Create integers `x, y, z := 1, 2, 3` and `ptrs := [3]*int{&x, &y, &z}`. Set `*ptrs[1] = 20` and add `7` to `*ptrs[2]`. Print `x`, `y`, and `z`.  
**Expected output:**
```text
1 20 10
```

### 88. Modify a struct array through a pointer
**Level:** Intermediate  
**Task:** Using the `Product` type, write `raise(products *[3]Product, percent int)` that raises every price by `percent` percent using integer arithmetic: `price += price * percent / 100`. Test with `[3]Product{{"Pen", 100}, {"Book", 200}, {"Bag", 50}}` and `10`; print the array.  
**Expected output:**
```text
[{Pen 110} {Book 220} {Bag 55}]
```

### 89. Slice an array and observe aliasing
**Level:** Intermediate  
**Task:** Given `a := [5]int{1, 2, 3, 4, 5}`, create `s := a[1:4]`. Print `s`, `len(s)`, and `cap(s)`. Then set `s[0] = 99` and print `a`.  
**Expected output:**
```text
[2 3 4] 3 4
[1 99 3 4 5]
```

### 90. Convert a slice to an array
**Level:** Intermediate  
**Task:** Given `s := []int{1, 2, 3, 4}`, convert it to `a := [4]int(s)`. Set `a[0] = 99` and print both `a` and `s` to show that the array conversion creates a copy.  
**Expected output:**
```text
[99 2 3 4] [1 2 3 4]
```

### 91. Sort an array by slicing it
**Level:** Beginner  
**Task:** Sort `[5]int{5, 2, 4, 1, 3}` in ascending order using `sort.Ints(a[:])` and print the array.  
**Expected output:**
```text
[1 2 3 4 5]
```

### 92. Fixed-size circular buffer
**Level:** Advanced  
**Task:** Implement `Ring` with `data [4]int`, `head int`, and `size int`, plus methods `Push(v int) bool` and `Pop() (int, bool)`. Push `1, 2, 3, 4`, then try to push `5` (should fail because it is full). Pop twice, then push `5`, then pop all remaining values. Print each push/pop result.  
**Expected output:**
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

### 93. Fixed-size stack
**Level:** Intermediate  
**Task:** Implement `Stack` with `data [5]int` and `top int`, plus methods `Push(v int) bool` and `Pop() (int, bool)`. Push `10, 20, 30`, pop once and print the value and `ok`, then pop until the stack is empty and print an additional empty-pop result.  
**Expected output:**
```text
30 true
20 true
10 true
0 false
```

### 94. Return a pointer to a local array
**Level:** Intermediate  
**Task:** Write `newCounter() *[3]int` that creates a local `[3]int`, sets element `0` to `1`, and returns its address. In `main`, increment `c[0]` by `10` and set `c[2] = 7`, then print `*c`. Explain in a comment why this is safe in Go.  
**Expected output:**
```text
[11 0 7]
```

### 95. Generic sum using array-to-slice conversion
**Level:** Advanced  
**Task:** Define a constraint `type Number interface { ~int | ~float64 }` and `func sum[T Number](values []T) T`. Call it with `[4]int{1, 2, 3, 4}` and `[3]float64{1.5, 2.5, 3.0}` by passing `a[:]` and `b[:]`. Print both sums.  
**Expected output:**
```text
10 7
```

---

## Part 9: Challenge problems (96–100)

### 96. Sieve of Eratosthenes with a fixed array
**Level:** Advanced  
**Task:** Use a `[31]bool` composite table to find all primes up to `30`. Store the primes in a `[10]int` and print the used prefix.  
**Expected output:**
```text
[2 3 5 7 11 13 17 19 23 29]
```

### 97. Maximum sum sliding window
**Level:** Advanced  
**Task:** Write `maxWindowSum(a [8]int, k int) (int, bool)` that returns the maximum sum of any contiguous subarray of length `k` in O(n) time, or `(0, false)` for invalid `k`. Test with `[8]int{2, 1, 5, 1, 3, 2, 8, 4}` and `k = 3`, printing `sum ok`.  
**Expected output:**
```text
14 true
```

### 98. Maximum subarray sum (Kadane's algorithm)
**Level:** Advanced  
**Task:** Write `maxSubarraySum(a [9]int) int` that returns the maximum sum of a non-empty contiguous subarray in O(n) time using Kadane's algorithm. Test with `[9]int{-2, 1, -3, 4, -1, 2, 1, -5, 4}`.  
**Expected output:**
```text
6
```

### 99. Validate a Sudoku row
**Level:** Intermediate  
**Task:** Write `validRow(row [9]int) bool` that reports whether a row contains each digit `1`–`9` exactly once, using a `[10]bool` seen table. Test with `[9]int{5, 3, 4, 6, 7, 8, 9, 1, 2}`, `[9]int{5, 3, 4, 6, 7, 8, 9, 1, 1}`, and `[9]int{5, 3, 4, 6, 7, 8, 9, 1, 10}`. Print the three results.  
**Expected output:**
```text
true false false
```

### 100. Spiral traversal of a matrix
**Level:** Advanced  
**Task:** Write `spiral(a [3][4]int)` that prints all elements of `[3][4]int{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}}` in clockwise spiral order, separated by spaces.  
**Expected output:**
```text
1 2 3 4 8 12 11 10 9 5 6 7
```
