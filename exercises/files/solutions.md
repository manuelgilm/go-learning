# Solutions: 30 Go Files and Data Formats Exercises

Each solution is a complete, runnable `package main` program. Save one to a file and run it with `go run`.

## Part 1: Text files and filesystem operations (1–12)

### 1. Write and read a text file
```go
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "goex")
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(path, []byte("hello file"), 0644); err != nil {
		panic(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	fmt.Print(string(data))
}
```
**Output:**
```text
hello file
```

### 2. Missing file error
```go
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "goex")
	defer os.RemoveAll(dir)

	_, err := os.ReadFile(filepath.Join(dir, "missing.txt"))
	fmt.Println(errors.Is(err, os.ErrNotExist))
}
```
**Output:**
```text
true
```

### 3. Write lines with bufio.Writer
```go
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "goex")
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "lines.txt")
	f, _ := os.Create(path)
	bw := bufio.NewWriter(f)
	fmt.Fprintln(bw, "a")
	fmt.Fprintln(bw, "b")
	bw.Flush()
	f.Close()
	data, _ := os.ReadFile(path)
	fmt.Print(string(data))
}
```
**Output:**
```text
a
b
```

### 4. Read file line by line
```go
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "goex")
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "scan.txt")
	os.WriteFile(path, []byte("one\ntwo\nthree\n"), 0644)
	f, _ := os.Open(path)
	defer f.Close()
	sc := bufio.NewScanner(f)
	count := 0
	for sc.Scan() {
		count++
	}
	fmt.Println(count)
}
```
**Output:**
```text
3
```

### 5. Count lines, words, and bytes
```go
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	dir, _ := os.MkdirTemp("", "goex")
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "wc.txt")
	os.WriteFile(path, []byte("go is fun\n"), 0644)
	data, _ := os.ReadFile(path)
	sc := bufio.NewScanner(bytes.NewReader(data))
	lines := 0
	words := 0
	for sc.Scan() {
		lines++
		words += len(strings.Fields(sc.Text()))
	}
	fmt.Println(lines, words, len(data))
}
```
**Output:**
```text
1 3 10
```

### 6. Append to a file
```go
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "goex")
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "append.txt")
	os.WriteFile(path, []byte("a\n"), 0644)
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	f.WriteString("b\n")
	f.Close()
	data, _ := os.ReadFile(path)
	fmt.Print(string(data))
}
```
**Output:**
```text
a
b
```

### 7. Copy a file with io.Copy
```go
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "goex")
	defer os.RemoveAll(dir)

	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")
	os.WriteFile(src, []byte("copy me"), 0644)
	in, _ := os.Open(src)
	out, _ := os.Create(dst)
	io.Copy(out, in)
	out.Close()
	in.Close()
	data, _ := os.ReadFile(dst)
	fmt.Print(string(data))
}
```
**Output:**
```text
copy me
```

### 8. File metadata with os.Stat
```go
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "goex")
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "stat.txt")
	os.WriteFile(path, []byte("abc"), 0644)
	info, _ := os.Stat(path)
	fmt.Println(info.Size(), info.IsDir())
}
```
**Output:**
```text
3 false
```

### 9. Create directories and a temp file
```go
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "goex")
	defer os.RemoveAll(dir)

	sub := filepath.Join(dir, "nested", "data")
	if err := os.MkdirAll(sub, 0755); err != nil {
		panic(err)
	}
	f, _ := os.CreateTemp(sub, "note-*.txt")
	f.WriteString("ok")
	name := f.Name()
	f.Close()
	data, _ := os.ReadFile(name)
	info, _ := os.Stat(sub)
	fmt.Println(string(data), info.IsDir())
}
```
**Output:**
```text
ok true
```

### 10. Rename and remove a file
```go
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "goex")
	defer os.RemoveAll(dir)

	oldPath := filepath.Join(dir, "old.txt")
	newPath := filepath.Join(dir, "new.txt")
	os.WriteFile(oldPath, []byte("data"), 0644)
	os.Rename(oldPath, newPath)
	data, _ := os.ReadFile(newPath)
	os.Remove(newPath)
	_, err := os.Stat(newPath)
	fmt.Println(string(data), errors.Is(err, os.ErrNotExist))
}
```
**Output:**
```text
data true
```

### 11. Buffered writer flush
```go
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "goex")
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "buffered.txt")
	f, _ := os.Create(path)
	bw := bufio.NewWriter(f)
	fmt.Fprintln(bw, "a")
	fmt.Fprintln(bw, "b")
	fmt.Fprintln(bw, "c")
	info, _ := os.Stat(path)
	before := info.Size()
	bw.Flush()
	f.Close()
	info, _ = os.Stat(path)
	fmt.Println(before, info.Size())
}
```
**Output:**
```text
0 6
```

### 12. Walk a directory tree
```go
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	dir, _ := os.MkdirTemp("", "goex")
	defer os.RemoveAll(dir)

	os.MkdirAll(filepath.Join(dir, "sub"), 0755)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	os.WriteFile(filepath.Join(dir, "sub", "b.txt"), []byte("b"), 0644)
	var files []string
	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(dir, path)
			files = append(files, rel)
		}
		return nil
	})
	sort.Strings(files)
	fmt.Println(strings.Join(files, " "))
}
```
**Output:**
```text
a.txt sub/b.txt
```

## Part 2: JSON (13–19)

### 13. Marshal a struct to JSON
```go
package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	type User struct {
		Name string
		Age  int
	}
	b, err := json.Marshal(User{"Ana", 30})
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))
}
```
**Output:**
```text
{"Name":"Ana","Age":30}
```

### 14. JSON struct tags and omitempty
```go
package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	type User struct {
		Name  string `json:"name"`
		Email string `json:"email,omitempty"`
	}
	b, _ := json.Marshal(User{"Ana", ""})
	fmt.Println(string(b))
}
```
**Output:**
```text
{"name":"Ana"}
```

### 15. Unmarshal JSON into a struct
```go
package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	type Repo struct {
		Name  string `json:"name"`
		Stars int    `json:"stars"`
	}
	var r Repo
	if err := json.Unmarshal([]byte(`{"name":"Go","stars":12}`), &r); err != nil {
		panic(err)
	}
	fmt.Println(r.Name, r.Stars)
}
```
**Output:**
```text
Go 12
```

### 16. Pretty-print JSON with an encoder
```go
package main

import (
	"encoding/json"
	"os"
)

func main() {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(map[string]int{"a": 1}); err != nil {
		panic(err)
	}
}
```
**Output:**
```text
{
  "a": 1
}
```

### 17. Write and read a JSON file
```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "goex")
	defer os.RemoveAll(dir)

	type Config struct {
		Name string `json:"name"`
		OK   bool   `json:"ok"`
	}
	path := filepath.Join(dir, "config.json")
	os.WriteFile(path, []byte(`{"name":"config","ok":true}`), 0644)
	data, _ := os.ReadFile(path)
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		panic(err)
	}
	fmt.Println(c.Name, c.OK)
}
```
**Output:**
```text
config true
```

### 18. Reject unknown JSON fields
```go
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func main() {
	type User struct {
		Name string `json:"name"`
	}
	check := func(s string) bool {
		dec := json.NewDecoder(strings.NewReader(s))
		dec.DisallowUnknownFields()
		var u User
		return dec.Decode(&u) != nil
	}
	fmt.Println(check(`{"name":"Ana","extra":1}`), check(`{"name":"Ana"}`))
}
```
**Output:**
```text
true false
```

### 19. Stream two JSON objects
```go
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func main() {
	type Item struct {
		N int `json:"n"`
	}
	dec := json.NewDecoder(strings.NewReader(`{"n":1} {"n":2}`))
	sum := 0
	for {
		var it Item
		if err := dec.Decode(&it); err != nil {
			break
		}
		sum += it.N
	}
	fmt.Println(sum)
}
```
**Output:**
```text
3
```

## Part 3: YAML (20–24)

### 20. Unmarshal YAML into a struct
```go
package main

import (
	"fmt"
	"gopkg.in/yaml.v3"
)

func main() {
	type Config struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	}
	var c Config
	if err := yaml.Unmarshal([]byte("host: localhost\nport: 8080\n"), &c); err != nil {
		panic(err)
	}
	fmt.Println(c.Host, c.Port)
}
```
**Output:**
```text
localhost 8080
```

### 21. Nested YAML config and lists
```go
package main

import (
	"fmt"
	"gopkg.in/yaml.v3"
)

func main() {
	type Config struct {
		Server struct {
			Host string `yaml:"host"`
		} `yaml:"server"`
		Tags []string `yaml:"tags"`
	}
	var c Config
	if err := yaml.Unmarshal([]byte("server:\n  host: localhost\ntags:\n  - go\n  - yaml\n"), &c); err != nil {
		panic(err)
	}
	fmt.Println(c.Server.Host, len(c.Tags))
}
```
**Output:**
```text
localhost 2
```

### 22. Marshal a struct to YAML
```go
package main

import (
	"fmt"
	"gopkg.in/yaml.v3"
)

func main() {
	type Config struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	}
	b, err := yaml.Marshal(Config{"localhost", 8080})
	if err != nil {
		panic(err)
	}
	fmt.Print(string(b))
}
```
**Output:**
```text
host: localhost
port: 8080
```

### 23. Validate YAML config
```go
package main

import (
	"errors"
	"fmt"
	"gopkg.in/yaml.v3"
)

func main() {
	type Config struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	}
	validate := func(s string) error {
		var c Config
		if err := yaml.Unmarshal([]byte(s), &c); err != nil {
			return err
		}
		if c.Host == "" {
			return errors.New("host required")
		}
		if c.Port < 1 || c.Port > 65535 {
			return errors.New("invalid port")
		}
		return nil
	}
	if err := validate("host: localhost\nport: 8080\n"); err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("ok")
	}
	fmt.Println(validate("port: 8080\n"))
}
```
**Output:**
```text
ok
host required
```

### 24. Convert YAML to JSON
```go
package main

import (
	"encoding/json"
	"fmt"
	"gopkg.in/yaml.v3"
)

func main() {
	type Config struct {
		Host string `yaml:"host" json:"host"`
		Port int    `yaml:"port" json:"port"`
	}
	var c Config
	if err := yaml.Unmarshal([]byte("host: localhost\nport: 8080\n"), &c); err != nil {
		panic(err)
	}
	b, _ := json.Marshal(c)
	fmt.Println(string(b))
}
```
**Output:**
```text
{"host":"localhost","port":8080}
```

## Part 4: CSV and XML (25–28)

### 25. Read CSV records
```go
package main

import (
	"encoding/csv"
	"fmt"
	"strings"
)

func main() {
	r := csv.NewReader(strings.NewReader("name,age\nAna,30\n"))
	records, err := r.ReadAll()
	if err != nil {
		panic(err)
	}
	fmt.Println(len(records), records[1])
}
```
**Output:**
```text
2 [Ana 30]
```

### 26. Parse CSV rows into structs
```go
package main

import (
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
)

func main() {
	type Person struct {
		Name string
		Age  int
	}
	r := csv.NewReader(strings.NewReader("name,age\nAna,30\nBob,x\n"))
	records, _ := r.ReadAll()
	valid, invalid := 0, 0
	for _, row := range records[1:] {
		age, err := strconv.Atoi(row[1])
		if err != nil {
			invalid++
			continue
		}
		_ = Person{row[0], age}
		valid++
	}
	fmt.Println(valid, invalid)
}
```
**Output:**
```text
1 1
```

### 27. Write CSV to a buffer
```go
package main

import (
	"encoding/csv"
	"fmt"
	"strings"
)

func main() {
	var b strings.Builder
	w := csv.NewWriter(&b)
	w.Write([]string{"name", "age"})
	w.Write([]string{"Ana", "30"})
	w.Flush()
	fmt.Print(strings.TrimSpace(b.String()))
}
```
**Output:**
```text
name,age
Ana,30
```

### 28. Unmarshal XML into a struct
```go
package main

import (
	"encoding/xml"
	"fmt"
)

func main() {
	type User struct {
		XMLName xml.Name `xml:"user"`
		Name    string   `xml:"name"`
	}
	var u User
	if err := xml.Unmarshal([]byte("<user><name>Ana</name></user>"), &u); err != nil {
		panic(err)
	}
	fmt.Println(u.Name)
}
```
**Output:**
```text
Ana
```

## Part 5: Combined capstones (29–30)

### 29. Config loader by extension
```go
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
)

func main() {
	dir, _ := os.MkdirTemp("", "goex")
	defer os.RemoveAll(dir)

	type Config struct {
		Host string `json:"host" yaml:"host"`
		Port int    `json:"port" yaml:"port"`
	}
	load := func(path string) (Config, error) {
		data, err := os.ReadFile(path)
		if err != nil {
			return Config{}, err
		}
		var c Config
		switch filepath.Ext(path) {
		case ".json":
			err = json.Unmarshal(data, &c)
		case ".yaml":
			err = yaml.Unmarshal(data, &c)
		default:
			err = errors.New("unsupported format")
		}
		return c, err
	}
	j := filepath.Join(dir, "config.json")
	y := filepath.Join(dir, "config.yaml")
	os.WriteFile(j, []byte(`{"host":"localhost","port":8080}`), 0644)
	os.WriteFile(y, []byte("host: localhost\nport: 9090\n"), 0644)
	cj, err := load(j)
	if err != nil {
		panic(err)
	}
	cy, err := load(y)
	if err != nil {
		panic(err)
	}
	fmt.Println("json", cj.Host, cj.Port)
	fmt.Println("yaml", cy.Host, cy.Port)
}
```
**Output:**
```text
json localhost 8080
yaml localhost 9090
```

### 30. CSV to JSON and YAML report
```go
package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	dir, _ := os.MkdirTemp("", "goex")
	defer os.RemoveAll(dir)

	type Row struct {
		Name  string `json:"name"`
		Price int    `json:"price"`
	}
	type Report struct {
		Count int `json:"count" yaml:"count"`
		Total int `json:"total" yaml:"total"`
	}
	r := csv.NewReader(strings.NewReader("name,price\npen,2\nbook,15\nbag,40\n"))
	records, _ := r.ReadAll()
	rep := Report{}
	for _, row := range records[1:] {
		p, err := strconv.Atoi(row[1])
		if err != nil {
			panic(err)
		}
		_ = Row{row[0], p}
		rep.Count++
		rep.Total += p
	}
	path := filepath.Join(dir, "summary.json")
	jb, _ := json.Marshal(rep)
	if err := os.WriteFile(path, jb, 0644); err != nil {
		panic(err)
	}
	readBack, _ := os.ReadFile(path)
	fmt.Println(string(readBack))
	yb, _ := yaml.Marshal(rep)
	fmt.Print(string(yb))
}
```
**Output:**
```text
{"count":3,"total":57}
count: 3
total: 57
```
