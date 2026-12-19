# 30 Go Files and Data Formats Exercises

Practice reading and writing files, walking directories, JSON, YAML, CSV, XML, and combined file-based data pipelines.

## Part 1: Text files and filesystem operations (1–12)

### 1. Write and read a text file
**Level:** Beginner  
**Task:** Create a temp directory, write `hello file` to `a.txt` with `os.WriteFile`, read it with `os.ReadFile`, and print its contents.  
**Expected output:**
```text
hello file
```

### 2. Missing file error
**Level:** Beginner  
**Task:** Try to read a nonexistent file in a temp directory and print whether `errors.Is(err, os.ErrNotExist)` is true.  
**Expected output:**
```text
true
```

### 3. Write lines with bufio.Writer
**Level:** Beginner  
**Task:** Write `a` and `b` as separate lines using `bufio.NewWriter`, flush, read the file, and print it with `fmt.Print`.  
**Expected output:**
```text
a
b
```

### 4. Read file line by line
**Level:** Beginner  
**Task:** Write `one\ntwo\nthree\n` to a temp file, scan it with `bufio.Scanner`, and print the number of lines.  
**Expected output:**
```text
3
```

### 5. Count lines, words, and bytes
**Level:** Beginner  
**Task:** For the file contents `go is fun\n`, count lines, words (with `strings.Fields`), and bytes using a scanner/read, then print `lines words bytes`.  
**Expected output:**
```text
1 3 10
```

### 6. Append to a file
**Level:** Beginner  
**Task:** Write `a\n` to a temp file, append `b\n` with `os.OpenFile` using `O_APPEND`, read the file, and print it.  
**Expected output:**
```text
a
b
```

### 7. Copy a file with io.Copy
**Level:** Beginner  
**Task:** Write `copy me` to `src.txt`, copy it to `dst.txt` with `io.Copy`, read the destination, and print its contents.  
**Expected output:**
```text
copy me
```

### 8. File metadata with os.Stat
**Level:** Beginner  
**Task:** Write `abc` to a temp file, call `os.Stat`, and print the file size and `info.IsDir()` separated by a space.  
**Expected output:**
```text
3 false
```

### 9. Create directories and a temp file
**Level:** Beginner  
**Task:** Create a nested directory under a temp dir with `os.MkdirAll`, create a temp file inside it with `os.CreateTemp`, write `ok`, and print the content and whether the directory exists.  
**Expected output:**
```text
ok true
```

### 10. Rename and remove a file
**Level:** Beginner  
**Task:** Write `data` to `old.txt`, rename it to `new.txt`, read it, remove it, and print the content plus whether `os.Stat` now reports not-exist.  
**Expected output:**
```text
data true
```

### 11. Buffered writer flush
**Level:** Beginner  
**Task:** Create a file, wrap it in `bufio.Writer`, write three lines (`a`, `b`, `c`), check file size before flush is `0`, flush, check size is `6`, and print `before after`.  
**Expected output:**
```text
0 6
```

### 12. Walk a directory tree
**Level:** Beginner  
**Task:** Create `a.txt` and `sub/b.txt` in a temp directory, use `filepath.WalkDir` to collect relative file paths, sort them, and print them separated by spaces.  
**Expected output:**
```text
a.txt sub/b.txt
```

## Part 2: JSON (13–19)

### 13. Marshal a struct to JSON
**Level:** Intermediate  
**Task:** Define `User{Name string; Age int}`, marshal `User{"Ana", 30}` with `json.Marshal`, and print the JSON string.  
**Expected output:**
```text
{"Name":"Ana","Age":30}
```

### 14. JSON struct tags and omitempty
**Level:** Intermediate  
**Task:** Define `User{Name string `json:"name"`; Email string `json:"email,omitempty"`}`. Marshal `User{"Ana", ""}` and print the JSON.  
**Expected output:**
```text
{"name":"Ana"}
```

### 15. Unmarshal JSON into a struct
**Level:** Intermediate  
**Task:** Unmarshal `{"name":"Go","stars":12}` into `Repo{Name string `json:"name"`; Stars int `json:"stars"`}` and print name and stars.  
**Expected output:**
```text
Go 12
```

### 16. Pretty-print JSON with an encoder
**Level:** Intermediate  
**Task:** Use `json.NewEncoder` on `os.Stdout`, set indentation to two spaces, encode `map[string]int{"a": 1}`, and print the result.  
**Expected output:**
```text
{
  "a": 1
}
```

### 17. Write and read a JSON file
**Level:** Intermediate  
**Task:** Write `{"name":"config","ok":true}` to a temp JSON file with `os.WriteFile`, read it back, unmarshal into a struct, and print `name ok`.  
**Expected output:**
```text
config true
```

### 18. Reject unknown JSON fields
**Level:** Intermediate  
**Task:** Decode `{"name":"Ana","extra":1}` and `{"name":"Ana"}` into a struct after calling `dec.DisallowUnknownFields()`. Print whether each decode returned an error, separated by a space.  
**Expected output:**
```text
true false
```

### 19. Stream two JSON objects
**Level:** Intermediate  
**Task:** Use `json.NewDecoder` on `{"n":1} {"n":2}` to decode two objects into a struct and print their sum.  
**Expected output:**
```text
3
```

## Part 3: YAML (20–24)

### 20. Unmarshal YAML into a struct
**Level:** Intermediate  
**Task:** Use `yaml.Unmarshal` on `host: localhost\nport: 8080\n` into a struct with `yaml` tags, and print host and port.  
**Expected output:**
```text
localhost 8080
```

### 21. Nested YAML config and lists
**Level:** Intermediate  
**Task:** Unmarshal `server:\n  host: localhost\ntags:\n  - go\n  - yaml\n` into nested config and tags, then print host and tag count.  
**Expected output:**
```text
localhost 2
```

### 22. Marshal a struct to YAML
**Level:** Intermediate  
**Task:** Marshal `Config{Host: "localhost", Port: 8080}` with `yaml.Marshal` and print the YAML text without an extra blank line.  
**Expected output:**
```text
host: localhost
port: 8080
```

### 23. Validate YAML config
**Level:** Intermediate  
**Task:** Unmarshal YAML into `Config{Host, Port}` and validate that host is not empty and port is in `1..65535`. Print `ok` for a valid config and the error for a missing host on separate lines.  
**Expected output:**
```text
ok
host required
```

### 24. Convert YAML to JSON
**Level:** Intermediate  
**Task:** Unmarshal `host: localhost\nport: 8080\n` into a struct tagged for both YAML and JSON, marshal it to JSON, and print the result.  
**Expected output:**
```text
{"host":"localhost","port":8080}
```

## Part 4: CSV and XML (25–28)

### 25. Read CSV records
**Level:** Intermediate  
**Task:** Use `csv.NewReader` on `name,age\nAna,30\n` to read all records with `ReadAll`, then print the number of records and the second record.  
**Expected output:**
```text
2 [Ana 30]
```

### 26. Parse CSV rows into structs
**Level:** Intermediate  
**Task:** Parse CSV `name,age\nAna,30\nBob,x\n` into structs, skipping rows with invalid age. Print the count of valid rows and the count of invalid rows.  
**Expected output:**
```text
1 1
```

### 27. Write CSV to a buffer
**Level:** Intermediate  
**Task:** Use `csv.NewWriter` on a `strings.Builder` to write header `name,age` and row `Ana,30`, flush, and print the trimmed CSV text.  
**Expected output:**
```text
name,age
Ana,30
```

### 28. Unmarshal XML into a struct
**Level:** Intermediate  
**Task:** Unmarshal `<user><name>Ana</name></user>` into a struct with an `XMLName` field and print the name.  
**Expected output:**
```text
Ana
```

## Part 5: Combined capstones (29–30)

### 29. Config loader by extension
**Level:** Advanced  
**Task:** Write JSON and YAML temp files for a `Config{Host, Port}` with tags for both formats. Write `load(path) (Config, error)` switching on `filepath.Ext` (`.json`/`.yaml`). Print `ext host port` for both files.  
**Expected output:**
```text
json localhost 8080
yaml localhost 9090
```

### 30. CSV to JSON and YAML report
**Level:** Advanced  
**Task:** Parse CSV `name,price\npen,2\nbook,15\nbag,40\n`, compute count and total, write a JSON summary to `summary.json`, read it back and print it, then marshal the same report as YAML and print it.  
**Expected output:**
```text
{"count":3,"total":57}
count: 3
total: 57
```
