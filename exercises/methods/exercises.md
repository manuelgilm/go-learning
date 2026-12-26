# 30 Go Method Exercises

Practice value and pointer receivers, named non-struct types, method values/expressions, embedding, Stringer, custom errors, and fluent APIs.

## Part 1: Receiver basics (1–8)

### 1. Value receiver
**Level:** Beginner  
**Task:** Define `type Counter int` with method `Value() int` returning `int(c)`. Create `Counter(5)` and print its value.  
**Expected output:**
```text
5
```

### 2. Pointer receiver mutation
**Level:** Beginner  
**Task:** Define `type Counter int` with `Inc()` that increments through a pointer receiver. Call it twice on `var c Counter` and print `c`.  
**Expected output:**
```text
2
```

### 3. Automatic address and dereference
**Level:** Beginner  
**Task:** Define `Box{N int}` with `Add(x int)` on a pointer receiver. Call it on an addressable value and through a pointer, then print `b.N` for `b := Box{2}` after adding `3` then `4`.  
**Expected output:**
```text
9
```

### 4. Value receiver copies
**Level:** Beginner  
**Task:** Define `Point{X int}` with `Bump()` that sets `p.X = 99` on a value receiver. Call it on `Point{1}` and print `X`.  
**Expected output:**
```text
1
```

### 5. Deposit with pointer receiver
**Level:** Beginner  
**Task:** Define `Account{Balance int}` with `Deposit(n int)` on a pointer receiver. Deposit `50` into an account and print the balance.  
**Expected output:**
```text
50
```

### 6. Method on a named float type
**Level:** Beginner  
**Task:** Define `type Celsius float64` with `Fahrenheit() float64` returning `c*9/5+32`. Print `Celsius(100).Fahrenheit()` with one decimal.  
**Expected output:**
```text
212.0
```

### 7. Method on a named slice type
**Level:** Beginner  
**Task:** Define `type IntList []int` with `Sum() int`. Print the sum of `IntList{1, 2, 3}`.  
**Expected output:**
```text
6
```

### 8. Methods on a named map type
**Level:** Beginner  
**Task:** Define `type Set map[string]bool` with `Add(k string)` and `Has(k string) bool`. Add `"go"` to a new set and print `Has("go")` and `Has("x")`.  
**Expected output:**
```text
true false
```

## Part 2: Method behavior and method values (9–16)

### 9. Implement String() for fmt
**Level:** Intermediate  
**Task:** Define `Point{X, Y int}` with `String() string` returning `(x,y)`. Print `Point{1, 2}` using `fmt.Println`.  
**Expected output:**
```text
(1,2)
```

### 10. Fluent method chaining
**Level:** Intermediate  
**Task:** Define `Builder{Text string}` with `Add(s string) *Builder` that appends `s` and returns the receiver. Build `"Go"` then `"!"` and print `.Text`.  
**Expected output:**
```text
Go!
```

### 11. Methods returning a new value
**Level:** Intermediate  
**Task:** Define `Rect{W, H float64}` with `Area() float64` and `Scale(f float64) Rect`. Print areas of `Rect{2, 3}` and its scaled copy by `2` with `%.0f`.  
**Expected output:**
```text
6 24
```

### 12. Value receiver and slice header
**Level:** Intermediate  
**Task:** Define `type List []int` with `Append(n int) List` returning `append(l, n)`. Print `l` and `l.Append(2)` for `List{1}`.  
**Expected output:**
```text
[1] [1 2]
```

### 13. Method value
**Level:** Intermediate  
**Task:** Define `Counter` with pointer method `Inc()`. Store `f := c.Inc`, call `f()` twice, and print `c` for `var c Counter`.  
**Expected output:**
```text
2
```

### 14. Method expression
**Level:** Intermediate  
**Task:** Define `Counter` with `Add(n int)` on `*Counter`. Use the method expression `(*Counter).Add` on `c := Counter(1)` with `4` and print `c`.  
**Expected output:**
```text
5
```

### 15. Method with validation error
**Level:** Intermediate  
**Task:** Define `type Password string` with `Validate() error` rejecting lengths under `4`. Print errors for `Password("go")` and `Password("golang")` on separate lines.  
**Expected output:**
```text
too short
<nil>
```

### 16. Lazy map initialization in a method
**Level:** Intermediate  
**Task:** Define `Cache{data map[string]int}` with `Set(k string, v int)` on a pointer receiver that initializes `data` if nil. Set `a=1` and print `c.data["a"]`.  
**Expected output:**
```text
1
```

## Part 3: Embedding and standard method interfaces (17–23)

### 17. Embedded method promotion
**Level:** Intermediate  
**Task:** Define `Animal{Name string}` with `Speak() string` returning `name + " makes a sound"`. Embed it in `Dog{Animal}` and print `Dog{Animal{"Rex"}}.Speak()`.  
**Expected output:**
```text
Rex makes a sound
```

### 18. Override a promoted method
**Level:** Intermediate  
**Task:** Using the same `Animal` and `Dog` types, define `Dog.Speak()` returning `name + " barks"`. Print `Dog{Animal{"Rex"}}.Speak()`.  
**Expected output:**
```text
Rex barks
```

### 19. Embed a pointer to a struct
**Level:** Intermediate  
**Task:** Define `Engine{Power int}` with pointer method `Start() string` returning `"100hp started"` for power 100. Embed `*Engine` in `Car`, create `Car{&Engine{100}}`, and print `Start()`.  
**Expected output:**
```text
100hp started
```

### 20. Custom fmt.Stringer
**Level:** Intermediate  
**Task:** Define `type Color int`, constant `Red Color = 1`, and `String() string` returning `red` for `Red` and `unknown` otherwise. Print `Red` and `Color(9)` separated by a space.  
**Expected output:**
```text
red unknown
```

### 21. Custom error type with Error()
**Level:** Intermediate  
**Task:** Define `ValidationError{Field string}` with `Error() string` returning `"invalid " + e.Field`. Assign `ValidationError{"email"}` to an `error` variable and print it.  
**Expected output:**
```text
invalid email
```

### 22. Stack type with methods
**Level:** Intermediate  
**Task:** Define `Stack{items []int}` with pointer methods `Push(v int)` and `Pop() (int, bool)`. Push `1, 2`, pop once, and print the value and remaining items.  
**Expected output:**
```text
2 [1]
```

### 23. Immutable-style method
**Level:** Intermediate  
**Task:** Define `User{Name string; Age int}` with value method `Birthday() User` returning a copy with age increased. Print ages of original `User{"Ana", 30}` and returned copy.  
**Expected output:**
```text
30 31
```

## Part 4: Combined designs (24–30)

### 24. Bank account methods
**Level:** Advanced  
**Task:** Define `Account{Balance int}` with `Deposit(n int)` and `Withdraw(n int) error` (reject non-positive amounts and overdrafts). Deposit `100`, withdraw `30`, then print balance and the error from withdrawing `200`.  
**Expected output:**
```text
70 insufficient funds
```

### 25. Mutual unit conversions
**Level:** Advanced  
**Task:** Define `Celsius` with `Fahrenheit()` and `Fahrenheit` with `Celsius()`. Print `Celsius(100).Fahrenheit()` and `Fahrenheit(212).Celsius()` with one decimal.  
**Expected output:**
```text
212.0 100.0
```

### 26. Shape area and perimeter methods
**Level:** Advanced  
**Task:** Define `Rectangle{W, H float64}` and `Circle{R float64}` each with `Area()` and `Perimeter()`. Print `Rect` area/perimeter for `{2, 3}` and `Circle` area/perimeter for radius `2`, all with `%.2f`.  
**Expected output:**
```text
Rect 6.00 10.00
Circle 12.57 12.57
```

### 27. Set type with methods
**Level:** Advanced  
**Task:** Define `type Set map[string]struct{}` with `Add`, `Remove`, `Has`, and `Len`. Add `a,b`, remove `a`, then print `Has("a")`, `Has("b")`, and `Len()`.  
**Expected output:**
```text
false true 1
```

### 28. Matrix methods
**Level:** Advanced  
**Task:** Define `type Matrix [2][2]int` with value method `Trace() int` and pointer method `Scale(k int)`. Print trace, scale `Matrix{{1,2},{3,4}}` by `2`, and print trace and matrix.  
**Expected output:**
```text
5
10 [[2 4] [6 8]]
```

### 29. Fluent query builder
**Level:** Advanced  
**Task:** Define `Query{parts []string}` with pointer methods `Where(s string) *Query` and `Limit(n int) *Query`, plus `String() string` joining parts with spaces. Build `Where("age>18").Limit(10)` and print it.  
**Expected output:**
```text
age>18 LIMIT 10
```

### 30. Counter type capstone
**Level:** Advanced  
**Task:** Define `Counter` with methods `Add(n int)`, `Inc()`, `Reset()`, and `Value() int`. Starting from zero, add `5`, increment, add `-2`, print value, reset, and print value again.  
**Expected output:**
```text
4
0
```
