# Solutions: 30 Go net/http Exercises

Each solution is a complete, runnable `package main` program. Save one to a file and run it with `go run`.

## Part 1: HTTP client (1–10)

### 1. Basic GET request
```go
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello"))
	}))
	defer srv.Close()
	resp, err := http.Get(srv.URL)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	fmt.Println(resp.StatusCode, string(b))
}
```
**Output:**
```text
200 hello
```

### 2. Decode a JSON response
```go
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

func main() {
	type Repo struct {
		Name  string `json:"name"`
		Stars int    `json:"stars"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"name":"go","stars":10}`)
	}))
	defer srv.Close()
	resp, _ := http.Get(srv.URL)
	defer resp.Body.Close()
	var repo Repo
	if err := json.NewDecoder(resp.Body).Decode(&repo); err != nil {
		panic(err)
	}
	fmt.Println(repo.Name, repo.Stars)
}
```
**Output:**
```text
go 10
```

### 3. Query parameters
```go
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
)

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "q=%s limit=%s", r.URL.Query().Get("q"), r.URL.Query().Get("limit"))
	}))
	defer srv.Close()
	params := url.Values{}
	params.Set("q", "go")
	params.Set("limit", "2")
	resp, err := http.Get(srv.URL + "?" + params.Encode())
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	fmt.Println(string(b))
}
```
**Output:**
```text
q=go limit=2
```

### 4. Custom request header
```go
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, r.Header.Get("X-Token"))
	}))
	defer srv.Close()
	req, _ := http.NewRequest("GET", srv.URL, nil)
	req.Header.Set("X-Token", "abc")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	fmt.Println(string(b))
}
```
**Output:**
```text
abc
```

### 5. POST JSON request
```go
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name string `json:"name"`
		}
		json.NewDecoder(r.Body).Decode(&in)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, "created %s", in.Name)
	}))
	defer srv.Close()
	resp, err := http.Post(srv.URL, "application/json", strings.NewReader(`{"name":"Ana"}`))
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	fmt.Println(resp.StatusCode, string(b))
}
```
**Output:**
```text
201 created Ana
```

### 6. Handle non-2xx responses
```go
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer srv.Close()
	resp, _ := http.Get(srv.URL)
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		fmt.Printf("status %d: %s\n", resp.StatusCode, strings.TrimSpace(string(b)))
	}
}
```
**Output:**
```text
status 404: not found
```

### 7. Client timeout
```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		w.Write([]byte("ok"))
	}))
	defer srv.Close()
	client := &http.Client{Timeout: 10 * time.Millisecond}
	_, err := client.Get(srv.URL)
	fmt.Println(err != nil)
}
```
**Output:**
```text
true
```

### 8. Context timeout
```go
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		w.Write([]byte("ok"))
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL, nil)
	_, err := http.DefaultClient.Do(req)
	fmt.Println(errors.Is(err, context.DeadlineExceeded))
}
```
**Output:**
```text
true
```

### 9. PUT and DELETE requests
```go
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "PUT" {
			io.WriteString(w, "updated")
		} else {
			io.WriteString(w, "deleted")
		}
	}))
	defer srv.Close()
	do := func(method string) string {
		req, _ := http.NewRequest(method, srv.URL, nil)
		resp, _ := http.DefaultClient.Do(req)
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return string(b)
	}
	fmt.Println(do("PUT"), do("DELETE"))
}
```
**Output:**
```text
updated deleted
```

### 10. Reusable client with retry
```go
package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
)

func main() {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(500)
			return
		}
		io.WriteString(w, "ok")
	}))
	defer srv.Close()
	type Client struct {
		base string
		hc   *http.Client
	}
	get := func(c *Client) (string, int, error) {
		for i := 1; i <= 3; i++ {
			resp, err := c.hc.Get(c.base)
			if err != nil {
				return "", i, err
			}
			b, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode < 500 {
				return strings.TrimSpace(string(b)), i, nil
			}
		}
		return "", 3, errors.New("retries exhausted")
	}
	body, attempts, err := get(&Client{srv.URL, srv.Client()})
	fmt.Println(body, attempts, err)
}
```
**Output:**
```text
ok 2 <nil>
```

## Part 2: Handlers and server basics (11–18)

### 11. Hello handler with ServeMux
```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello"))
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/hello", nil)
	mux.ServeHTTP(rec, req)
	fmt.Println(rec.Code, strings.TrimSpace(rec.Body.String()))
}
```
**Output:**
```text
200 hello
```

### 12. JSON response with status
```go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func main() {
	h := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest("GET", "/", nil))
	fmt.Println(rec.Code, rec.Header().Get("Content-Type"), strings.TrimSpace(rec.Body.String()))
}
```
**Output:**
```text
201 application/json {"status":"ok"}
```

### 13. Decode and validate JSON body
```go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func main() {
	type Req struct {
		Name string `json:"name"`
	}
	h := func(w http.ResponseWriter, r *http.Request) {
		var in Req
		json.NewDecoder(r.Body).Decode(&in)
		w.Header().Set("Content-Type", "application/json")
		if in.Name == "" {
			w.WriteHeader(400)
			json.NewEncoder(w).Encode(map[string]string{"error": "name required"})
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"message": "hello " + in.Name})
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"name":"Ana"}`))
	h(rec, req)
	fmt.Println(rec.Code, strings.TrimSpace(rec.Body.String()))
}
```
**Output:**
```text
200 {"message":"hello Ana"}
```

### 14. Path parameters with Go 1.22 patterns
```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "item %s", r.PathValue("id"))
	})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/items/42", nil))
	fmt.Println(strings.TrimSpace(rec.Body.String()))
}
```
**Output:**
```text
item 42
```

### 15. Query filtering handler
```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /search", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		if q == "" {
			http.Error(w, "q required", 400)
			return
		}
		fmt.Fprintf(w, "q=%s", q)
	})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/search?q=go", nil))
	fmt.Println(rec.Code, strings.TrimSpace(rec.Body.String()))
}
```
**Output:**
```text
200 q=go
```

### 16. Read form data and headers
```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func main() {
	h := func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		fmt.Fprintf(w, "%s-%s", r.FormValue("name"), r.Header.Get("X-Trace"))
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/", strings.NewReader("name=Ana"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Trace", "t1")
	h(rec, req)
	fmt.Println(strings.TrimSpace(rec.Body.String()))
}
```
**Output:**
```text
Ana-t1
```

### 17. Consistent JSON error helper
```go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func main() {
	writeError := func(w http.ResponseWriter, code int, msg string) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(map[string]string{"error": msg})
	}
	rec := httptest.NewRecorder()
	writeError(rec, 404, "not found")
	fmt.Println(rec.Code, strings.TrimSpace(rec.Body.String()))
}
```
**Output:**
```text
404 {"error":"not found"}
```

### 18. Test handlers with httptest
```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func main() {
	h := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			w.WriteHeader(405)
			return
		}
		w.Write([]byte("ok"))
	}
	rec1 := httptest.NewRecorder()
	h(rec1, httptest.NewRequest("GET", "/", nil))
	rec2 := httptest.NewRecorder()
	h(rec2, httptest.NewRequest("POST", "/", nil))
	fmt.Println(rec1.Code, strings.TrimSpace(rec1.Body.String()), rec2.Code)
}
```
**Output:**
```text
200 ok 405
```

## Part 3: CRUD, middleware, and server lifecycle (19–25)

### 19. In-memory create and list API
```go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func main() {
	var items []string
	mux := http.NewServeMux()
	mux.HandleFunc("POST /items", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name string `json:"name"`
		}
		json.NewDecoder(r.Body).Decode(&in)
		items = append(items, in.Name)
		w.WriteHeader(201)
	})
	mux.HandleFunc("GET /items", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(items)
	})
	run := func(method, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, "/items", strings.NewReader(body)))
		return rec
	}
	rec1 := run("POST", `{"name":"a"}`)
	run("POST", `{"name":"b"}`)
	rec2 := run("GET", "")
	fmt.Println(rec1.Code, rec2.Code, strings.TrimSpace(rec2.Body.String()))
}
```
**Output:**
```text
201 200 ["a","b"]
```

### 20. Get, update, and delete by ID
```go
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
)

func main() {
	items := map[int]string{1: "one"}
	idOf := func(r *http.Request) int {
		id, _ := strconv.Atoi(r.PathValue("id"))
		return id
	}
	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		delete(items, idOf(r))
		w.WriteHeader(204)
	})
	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, ok := items[idOf(r)]
		if !ok {
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, v)
	})
	rec1 := httptest.NewRecorder()
	mux.ServeHTTP(rec1, httptest.NewRequest("DELETE", "/items/1", nil))
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, httptest.NewRequest("GET", "/items/1", nil))
	fmt.Println(rec1.Code, rec2.Code)
}
```
**Output:**
```text
204 404
```

### 21. Logging middleware
```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ok", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	logger := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Println("log:", r.Method, r.URL.Path)
			next.ServeHTTP(w, r)
		})
	}
	rec := httptest.NewRecorder()
	logger(mux).ServeHTTP(rec, httptest.NewRequest("GET", "/ok", nil))
	fmt.Println(rec.Code, rec.Body.String())
}
```
**Output:**
```text
log: GET /ok
200 ok
```

### 22. Bearer authentication middleware
```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /data", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("secret data"))
	})
	auth := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer secret" {
				http.Error(w, "unauthorized", 401)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
	h := auth(mux)
	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, httptest.NewRequest("GET", "/data", nil))
	fmt.Println(rec1.Code, strings.TrimSpace(rec1.Body.String()))
	rec2 := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/data", nil)
	req.Header.Set("Authorization", "Bearer secret")
	h.ServeHTTP(rec2, req)
	fmt.Println(rec2.Code, strings.TrimSpace(rec2.Body.String()))
}
```
**Output:**
```text
401 unauthorized
200 secret data
```

### 23. Request-ID middleware
```go
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

func main() {
	type ctxKey string
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, r.Context().Value(ctxKey("id")).(string))
	})
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = "none"
		}
		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), ctxKey("id"), id)
		mux.ServeHTTP(w, r.WithContext(ctx))
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Request-ID", "abc")
	h.ServeHTTP(rec, req)
	fmt.Println(rec.Header().Get("X-Request-ID"), rec.Body.String())
}
```
**Output:**
```text
abc abc
```

### 24. Panic recovery middleware
```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /panic", func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})
	recoverMW := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if recover() != nil {
					http.Error(w, "internal error", 500)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
	rec := httptest.NewRecorder()
	recoverMW(mux).ServeHTTP(rec, httptest.NewRequest("GET", "/panic", nil))
	fmt.Println(rec.Code, strings.TrimSpace(rec.Body.String()))
}
```
**Output:**
```text
500 internal error
```

### 25. Server timeouts and shutdown
```go
package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "pong")
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: time.Second,
		WriteTimeout:      time.Second,
	}
	go srv.Serve(ln)
	resp, err := http.Get("http://" + ln.Addr().String() + "/ping")
	if err != nil {
		panic(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Println(resp.StatusCode, string(b))
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	fmt.Println("shutdown", srv.Shutdown(ctx))
}
```
**Output:**
```text
200 pong
shutdown <nil>
```

## Part 4: Integration and capstones (26–30)

### 26. Client-server CRUD integration
```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	type Task struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /tasks", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title string `json:"title"`
		}
		json.NewDecoder(r.Body).Decode(&in)
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(Task{1, in.Title})
	})
	mux.HandleFunc("GET /tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(Task{1, "learn"})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	b, _ := json.Marshal(map[string]string{"title": "learn"})
	resp, _ := http.Post(srv.URL+"/tasks", "application/json", bytes.NewReader(b))
	var created Task
	json.NewDecoder(resp.Body).Decode(&created)
	resp.Body.Close()
	resp2, _ := http.Get(srv.URL + "/tasks/1")
	var got Task
	json.NewDecoder(resp2.Body).Decode(&got)
	resp2.Body.Close()
	fmt.Println(created.Title, got.Title)
}
```
**Output:**
```text
learn learn
```

### 27. Multipart file upload
```go
package main

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
)

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f, _, err := r.FormFile("file")
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		defer f.Close()
		b, _ := io.ReadAll(f)
		io.WriteString(w, "received: "+string(b))
	}))
	defer srv.Close()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, _ := mw.CreateFormFile("file", "a.txt")
	io.WriteString(part, "hello")
	mw.Close()
	resp, err := http.Post(srv.URL+"/upload", mw.FormDataContentType(), &buf)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	fmt.Print(string(b))
}
```
**Output:**
```text
received: hello
```

### 28. Concurrent API fetcher
```go
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "v%s", strings.TrimPrefix(r.URL.Path, "/"))
	}))
	defer srv.Close()
	results := make([]string, 4)
	var wg sync.WaitGroup
	for i := 1; i <= 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			resp, err := http.Get(fmt.Sprintf("%s/%d", srv.URL, i))
			if err != nil {
				return
			}
			defer resp.Body.Close()
			b, _ := io.ReadAll(resp.Body)
			results[i-1] = string(b)
		}(i)
	}
	wg.Wait()
	fmt.Println(results)
}
```
**Output:**
```text
[v1 v2 v3 v4]
```

### 29. File-backed JSON notes API
```go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	type Note struct {
		Text string `json:"text"`
	}
	dir, _ := os.MkdirTemp("", "notes")
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "notes.json")
	os.WriteFile(path, []byte("[]"), 0644)
	readNotes := func() []Note {
		data, _ := os.ReadFile(path)
		var notes []Note
		json.Unmarshal(data, &notes)
		return notes
	}
	writeNotes := func(notes []Note) {
		data, _ := json.Marshal(notes)
		os.WriteFile(path, data, 0644)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(readNotes())
	})
	mux.HandleFunc("POST /notes", func(w http.ResponseWriter, r *http.Request) {
		var n Note
		json.NewDecoder(r.Body).Decode(&n)
		if n.Text == "" {
			http.Error(w, "text required", 400)
			return
		}
		writeNotes(append(readNotes(), n))
		w.WriteHeader(201)
	})
	rec1 := httptest.NewRecorder()
	mux.ServeHTTP(rec1, httptest.NewRequest("POST", "/notes", strings.NewReader(`{"text":"hi"}`)))
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, httptest.NewRequest("GET", "/notes", nil))
	fmt.Println(rec1.Code, rec2.Code, strings.TrimSpace(rec2.Body.String()))
}
```
**Output:**
```text
201 200 [{"text":"hi"}]
```

### 30. Hardened health service capstone
```go
package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "ok")
	})
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println(r.Method, r.URL.Path)
		mux.ServeHTTP(w, r)
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: time.Second,
		WriteTimeout:      time.Second,
	}
	go srv.Serve(ln)
	resp, err := http.Get("http://" + ln.Addr().String() + "/health")
	if err != nil {
		panic(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Println(resp.StatusCode, string(b))
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	srv.Shutdown(ctx)
	fmt.Println("stopped")
}
```
**Output:**
```text
GET /health
200 ok
stopped
```
