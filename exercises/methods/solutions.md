# Solutions: 30 Go Method Exercises

Each solution is a complete, runnable `package main` program. Save one to a file and run it with `go run`.

## Part 1: Receiver basics (1–8)

### 1. Value receiver
```go
package main

import "fmt"

type Counter int

func (c Counter) Value() int { return int(c) }
func main() {
	fmt.Println(Counter(5).Value())
}
```
**Output:**
```text
5
```

### 2. Pointer receiver mutation
```go
package main

import "fmt"

type Counter int

func (c *Counter) Inc() { *c = *c + 1 }
func main() {
	var c Counter
	c.Inc()
	c.Inc()
	fmt.Println(c)
}
```
**Output:**
```text
2
```

### 3. Automatic address and dereference
```go
package main

import "fmt"

type Box struct{ N int }

func (b *Box) Add(x int) { b.N += x }
func main() {
	b := Box{2}
	b.Add(3)
	p := &b
	p.Add(4)
	fmt.Println(b.N)
}
```
**Output:**
```text
9
```

### 4. Value receiver copies
```go
package main

import "fmt"

type Point struct{ X int }

func (p Point) Bump() { p.X = 99 }
func main() {
	p := Point{1}
	p.Bump()
	fmt.Println(p.X)
}
```
**Output:**
```text
1
```

### 5. Deposit with pointer receiver
```go
package main

import "fmt"

type Account struct{ Balance int }

func (a *Account) Deposit(n int) { a.Balance += n }
func main() {
	a := &Account{}
	a.Deposit(50)
	fmt.Println(a.Balance)
}
```
**Output:**
```text
50
```

### 6. Method on a named float type
```go
package main

import "fmt"

type Celsius float64

func (c Celsius) Fahrenheit() float64 { return float64(c)*9/5 + 32 }
func main() {
	fmt.Printf("%.1f\n", Celsius(100).Fahrenheit())
}
```
**Output:**
```text
212.0
```

### 7. Method on a named slice type
```go
package main

import "fmt"

type IntList []int

func (l IntList) Sum() int {
	t := 0
	for _, v := range l {
		t += v
	}
	return t
}
func main() { fmt.Println(IntList{1, 2, 3}.Sum()) }
```
**Output:**
```text
6
```

### 8. Methods on a named map type
```go
package main

import "fmt"

type Set map[string]bool

func (s Set) Add(k string)      { s[k] = true }
func (s Set) Has(k string) bool { return s[k] }
func main() {
	s := Set{}
	s.Add("go")
	fmt.Println(s.Has("go"), s.Has("x"))
}
```
**Output:**
```text
true false
```

## Part 2: Method behavior and method values (9–16)

### 9. Implement String() for fmt
```go
package main

import "fmt"

type Point struct{ X, Y int }

func (p Point) String() string { return fmt.Sprintf("(%d,%d)", p.X, p.Y) }
func main()                    { fmt.Println(Point{1, 2}) }
```
**Output:**
```text
(1,2)
```

### 10. Fluent method chaining
```go
package main

import "fmt"

type Builder struct{ Text string }

func (b *Builder) Add(s string) *Builder {
	b.Text += s
	return b
}
func main() {
	b := &Builder{}
	fmt.Println(b.Add("Go").Add("!").Text)
}
```
**Output:**
```text
Go!
```

### 11. Methods returning a new value
```go
package main

import "fmt"

type Rect struct{ W, H float64 }

func (r Rect) Area() float64        { return r.W * r.H }
func (r Rect) Scale(f float64) Rect { return Rect{r.W * f, r.H * f} }
func main() {
	r := Rect{2, 3}
	s := r.Scale(2)
	fmt.Printf("%.0f %.0f\n", r.Area(), s.Area())
}
```
**Output:**
```text
6 24
```

### 12. Value receiver and slice header
```go
package main

import "fmt"

type List []int

func (l List) Append(n int) List { return append(l, n) }
func main() {
	l := List{1}
	l2 := l.Append(2)
	fmt.Println(l, l2)
}
```
**Output:**
```text
[1] [1 2]
```

### 13. Method value
```go
package main

import "fmt"

type Counter int

func (c *Counter) Inc() { *c = *c + 1 }
func main() {
	var c Counter
	f := c.Inc
	f()
	f()
	fmt.Println(c)
}
```
**Output:**
```text
2
```

### 14. Method expression
```go
package main

import "fmt"

type Counter int

func (c *Counter) Add(n int) { *c += Counter(n) }
func main() {
	c := Counter(1)
	f := (*Counter).Add
	f(&c, 4)
	fmt.Println(c)
}
```
**Output:**
```text
5
```

### 15. Method with validation error
```go
package main

import (
	"errors"
	"fmt"
)

type Password string

func (p Password) Validate() error {
	if len(p) < 4 {
		return errors.New("too short")
	}
	return nil
}
func main() {
	fmt.Println(Password("go").Validate())
	fmt.Println(Password("golang").Validate())
}
```
**Output:**
```text
too short
<nil>
```

### 16. Lazy map initialization in a method
```go
package main

import "fmt"

type Cache struct{ data map[string]int }

func (c *Cache) Set(k string, v int) {
	if c.data == nil {
		c.data = map[string]int{}
	}
	c.data[k] = v
}
func main() {
	c := &Cache{}
	c.Set("a", 1)
	fmt.Println(c.data["a"])
}
```
**Output:**
```text
1
```

## Part 3: Embedding and standard method interfaces (17–23)

### 17. Embedded method promotion
```go
package main

import "fmt"

type Animal struct{ Name string }

func (a Animal) Speak() string { return a.Name + " makes a sound" }

type Dog struct{ Animal }

func main() { fmt.Println(Dog{Animal{"Rex"}}.Speak()) }
```
**Output:**
```text
Rex makes a sound
```

### 18. Override a promoted method
```go
package main

import "fmt"

type Animal struct{ Name string }

func (a Animal) Speak() string { return a.Name + " makes a sound" }

type Dog struct{ Animal }

func (d Dog) Speak() string { return d.Name + " barks" }
func main()                 { fmt.Println(Dog{Animal{"Rex"}}.Speak()) }
```
**Output:**
```text
Rex barks
```

### 19. Embed a pointer to a struct
```go
package main

import "fmt"

type Engine struct{ Power int }

func (e *Engine) Start() string { return fmt.Sprintf("%dhp started", e.Power) }

type Car struct{ *Engine }

func main() {
	c := Car{&Engine{100}}
	fmt.Println(c.Start())
}
```
**Output:**
```text
100hp started
```

### 20. Custom fmt.Stringer
```go
package main

import "fmt"

type Color int

const Red Color = 1

func (c Color) String() string {
	if c == Red {
		return "red"
	}
	return "unknown"
}
func main() { fmt.Println(Red, Color(9)) }
```
**Output:**
```text
red unknown
```

### 21. Custom error type with Error()
```go
package main

import "fmt"

type ValidationError struct{ Field string }

func (e ValidationError) Error() string { return "invalid " + e.Field }
func main() {
	var err error = ValidationError{"email"}
	fmt.Println(err)
}
```
**Output:**
```text
invalid email
```

### 22. Stack type with methods
```go
package main

import "fmt"

type Stack struct{ items []int }

func (s *Stack) Push(v int) { s.items = append(s.items, v) }
func (s *Stack) Pop() (int, bool) {
	if len(s.items) == 0 {
		return 0, false
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}
func main() {
	var s Stack
	s.Push(1)
	s.Push(2)
	v, _ := s.Pop()
	fmt.Println(v, s.items)
}
```
**Output:**
```text
2 [1]
```

### 23. Immutable-style method
```go
package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func (u User) Birthday() User {
	u.Age++
	return u
}
func main() {
	u := User{"Ana", 30}
	v := u.Birthday()
	fmt.Println(u.Age, v.Age)
}
```
**Output:**
```text
30 31
```

## Part 4: Combined designs (24–30)

### 24. Bank account methods
```go
package main

import (
	"errors"
	"fmt"
)

type Account struct{ Balance int }

func (a *Account) Deposit(n int) error {
	if n <= 0 {
		return errors.New("invalid amount")
	}
	a.Balance += n
	return nil
}
func (a *Account) Withdraw(n int) error {
	if n <= 0 {
		return errors.New("invalid amount")
	}
	if n > a.Balance {
		return errors.New("insufficient funds")
	}
	a.Balance -= n
	return nil
}
func main() {
	a := &Account{}
	a.Deposit(100)
	a.Withdraw(30)
	fmt.Println(a.Balance, a.Withdraw(200))
}
```
**Output:**
```text
70 insufficient funds
```

### 25. Mutual unit conversions
```go
package main

import "fmt"

type Celsius float64
type Fahrenheit float64

func (c Celsius) Fahrenheit() float64 { return float64(c)*9/5 + 32 }
func (f Fahrenheit) Celsius() float64 { return (float64(f) - 32) * 5 / 9 }
func main() {
	fmt.Printf("%.1f %.1f\n", Celsius(100).Fahrenheit(), Fahrenheit(212).Celsius())
}
```
**Output:**
```text
212.0 100.0
```

### 26. Shape area and perimeter methods
```go
package main

import (
	"fmt"
	"math"
)

type Rectangle struct{ W, H float64 }
type Circle struct{ R float64 }

func (r Rectangle) Area() float64      { return r.W * r.H }
func (r Rectangle) Perimeter() float64 { return 2 * (r.W + r.H) }
func (c Circle) Area() float64         { return math.Pi * c.R * c.R }
func (c Circle) Perimeter() float64    { return 2 * math.Pi * c.R }
func main() {
	r := Rectangle{2, 3}
	c := Circle{2}
	fmt.Printf("Rect %.2f %.2f\n", r.Area(), r.Perimeter())
	fmt.Printf("Circle %.2f %.2f\n", c.Area(), c.Perimeter())
}
```
**Output:**
```text
Rect 6.00 10.00
Circle 12.57 12.57
```

### 27. Set type with methods
```go
package main

import "fmt"

type Set map[string]struct{}

func (s Set) Add(k string)    { s[k] = struct{}{} }
func (s Set) Remove(k string) { delete(s, k) }
func (s Set) Has(k string) bool {
	_, ok := s[k]
	return ok
}
func (s Set) Len() int { return len(s) }
func main() {
	s := Set{}
	s.Add("a")
	s.Add("b")
	s.Remove("a")
	fmt.Println(s.Has("a"), s.Has("b"), s.Len())
}
```
**Output:**
```text
false true 1
```

### 28. Matrix methods
```go
package main

import "fmt"

type Matrix [2][2]int

func (m Matrix) Trace() int { return m[0][0] + m[1][1] }
func (m *Matrix) Scale(k int) {
	for i := range m {
		for j := range m[i] {
			m[i][j] *= k
		}
	}
}
func main() {
	m := Matrix{{1, 2}, {3, 4}}
	fmt.Println(m.Trace())
	m.Scale(2)
	fmt.Println(m.Trace(), m)
}
```
**Output:**
```text
5
10 [[2 4] [6 8]]
```

### 29. Fluent query builder
```go
package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Query struct{ parts []string }

func (q *Query) Where(s string) *Query {
	q.parts = append(q.parts, s)
	return q
}
func (q *Query) Limit(n int) *Query {
	q.parts = append(q.parts, "LIMIT "+strconv.Itoa(n))
	return q
}
func (q Query) String() string { return strings.Join(q.parts, " ") }
func main() {
	q := &Query{}
	fmt.Println(q.Where("age>18").Limit(10))
}
```
**Output:**
```text
age>18 LIMIT 10
```

### 30. Counter type capstone
```go
package main

import "fmt"

type Counter struct{ n int }

func (c *Counter) Add(n int) { c.n += n }
func (c *Counter) Inc()      { c.n++ }
func (c *Counter) Reset()    { c.n = 0 }
func (c Counter) Value() int { return c.n }
func main() {
	var c Counter
	c.Add(5)
	c.Inc()
	c.Add(-2)
	fmt.Println(c.Value())
	c.Reset()
	fmt.Println(c.Value())
}
```
**Output:**
```text
4
0
```
