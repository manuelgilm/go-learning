# 30 Go net/http Exercises

Practice HTTP clients, handlers, routing, JSON APIs, middleware, CRUD endpoints, timeouts, graceful shutdown, and offline client-server integration with net/http.

## Part 1: HTTP client (1–10)

### 1. Basic GET request
**Level:** Beginner  
**Task:** Start an `httptest.Server` returning `hello`. Use `http.Get`, read and close the body, and print status code and body.  
**Expected output:**
```text
200 hello
```

### 2. Decode a JSON response
**Level:** Beginner  
**Task:** Serve `{"name":"go","stars":10}` from an `httptest.Server`, decode it into a struct with `json.NewDecoder`, and print name and stars.  
**Expected output:**
```text
go 10
```

### 3. Query parameters
**Level:** Beginner  
**Task:** Use `url.Values` to send `q=go` and `limit=2` to an `httptest.Server` that echoes `q=<q> limit=<limit>`. Read and print the body.  
**Expected output:**
```text
q=go limit=2
```

### 4. Custom request header
**Level:** Beginner  
**Task:** Create a request with `http.NewRequest`, set `X-Token: abc`, send it, and print the echoed token from the server.  
**Expected output:**
```text
abc
```

### 5. POST JSON request
**Level:** Beginner  
**Task:** POST `{"name":"Ana"}` as JSON to an `httptest.Server` that decodes the name and replies `created Ana` with status 201. Print status and body.  
**Expected output:**
```text
201 created Ana
```

### 6. Handle non-2xx responses
**Level:** Beginner  
**Task:** Serve a 404 with body `not found`. Write a helper that reads the body and returns an error `status 404: not found` for non-2xx responses. Call it and print the error.  
**Expected output:**
```text
status 404: not found
```

### 7. Client timeout
**Level:** Beginner  
**Task:** Serve a response after a 50ms delay. Use `http.Client{Timeout: 10 * time.Millisecond}` and print whether `Get` returned an error.  
**Expected output:**
```text
true
```

### 8. Context timeout
**Level:** Beginner  
**Task:** Serve after a 50ms delay. Send a request with a 10ms context timeout using `http.NewRequestWithContext`, then print whether `errors.Is(err, context.DeadlineExceeded)` is true.  
**Expected output:**
```text
true
```

### 9. PUT and DELETE requests
**Level:** Beginner  
**Task:** Serve `updated` for PUT and `deleted` for DELETE. Use `http.NewRequest` and `http.DefaultClient.Do` for both, print their bodies separated by a space.  
**Expected output:**
```text
updated deleted
```

### 10. Reusable client with retry
**Level:** Beginner  
**Task:** Serve a 500 on the first request and `ok` on the second. Implement a small client that retries up to 3 times on 5xx and returns body and attempt count. Print `body attempts err`.  
**Expected output:**
```text
ok 2 <nil>
```

## Part 2: Handlers and server basics (11–18)

### 11. Hello handler with ServeMux
**Level:** Intermediate  
**Task:** Register `GET /hello` returning `hello` on an `http.NewServeMux`, call it with `httptest.NewRecorder`, and print status and body.  
**Expected output:**
```text
200 hello
```

### 12. JSON response with status
**Level:** Intermediate  
**Task:** Write a handler that sets `Content-Type: application/json`, returns 201, and encodes `{"status":"ok"}` with `json.NewEncoder`. Test it with a recorder and print status, content type, and body.  
**Expected output:**
```text
201 application/json {"status":"ok"}
```

### 13. Decode and validate JSON body
**Level:** Intermediate  
**Task:** Write a handler decoding `{"name":"Ana"}`; respond 200 with `{"message":"hello Ana"}` and 400 with `{"error":"name required"}` for an empty name. Test the valid request via a recorder and print status and body.  
**Expected output:**
```text
200 {"message":"hello Ana"}
```

### 14. Path parameters with Go 1.22 patterns
**Level:** Intermediate  
**Task:** Register `GET /items/{id}` that writes `item <id>`, request `/items/42` through a recorder, and print the body.  
**Expected output:**
```text
item 42
```

### 15. Query filtering handler
**Level:** Intermediate  
**Task:** Register `GET /search` that writes `q=<q>` and returns 400 if `q` is empty. Test `/search?q=go` with a recorder and print status and body.  
**Expected output:**
```text
200 q=go
```

### 16. Read form data and headers
**Level:** Intermediate  
**Task:** Write a POST handler that returns `<name>-<X-Trace>`. Send a form request with `name=Ana` and header `X-Trace: t1` to a recorder, then print the body.  
**Expected output:**
```text
Ana-t1
```

### 17. Consistent JSON error helper
**Level:** Intermediate  
**Task:** Write `writeError(w, code, msg)` encoding `{"error":msg}`. Call it with `404, "not found"` on a recorder and print status and body.  
**Expected output:**
```text
404 {"error":"not found"}
```

### 18. Test handlers with httptest
**Level:** Intermediate  
**Task:** Write a handler that allows only GET (200 `ok`) and returns 405 otherwise. Use `httptest.NewRecorder` for GET and POST and print `getCode getBody postCode`.  
**Expected output:**
```text
200 ok 405
```

## Part 3: CRUD, middleware, and server lifecycle (19–25)

### 19. In-memory create and list API
**Level:** Intermediate  
**Task:** Register `POST /items` (decode `{"name"}`, append, return 201) and `GET /items` (JSON-encode the names). Create `a` and `b` via recorders, call GET, and print first create status, GET status, and list body.  
**Expected output:**
```text
201 200 ["a","b"]
```

### 20. Get, update, and delete by ID
**Level:** Intermediate  
**Task:** Use `map[int]string{1: "one"}`. Register GET/PUT/DELETE handlers for `/items/{id}` using `r.PathValue("id")` and `strconv.Atoi`. Delete item 1, then GET it. Print delete status and missing GET status.  
**Expected output:**
```text
204 404
```

### 21. Logging middleware
**Level:** Intermediate  
**Task:** Write middleware that prints `log: <method> <path>` before calling the next handler. Wrap `GET /ok` returning `ok`, invoke with a recorder, and print status and body after the log line.  
**Expected output:**
```text
log: GET /ok
200 ok
```

### 22. Bearer authentication middleware
**Level:** Intermediate  
**Task:** Write middleware allowing only `Authorization: Bearer secret`, otherwise 401 `unauthorized`. Test a request without auth and one with auth against a handler returning `secret data`, printing `code body` per line.  
**Expected output:**
```text
401 unauthorized
200 secret data
```

### 23. Request-ID middleware
**Level:** Intermediate  
**Task:** Write middleware that reads `X-Request-ID` (default `none`), sets it on the response, and stores it in the request context for the handler. Handler writes the context value. Test with header `abc` and print response header and body.  
**Expected output:**
```text
abc abc
```

### 24. Panic recovery middleware
**Level:** Intermediate  
**Task:** Write middleware that recovers panics and responds with 500 `internal error`. Wrap a handler that panics, test with a recorder, and print status and trimmed body.  
**Expected output:**
```text
500 internal error
```

### 25. Server timeouts and shutdown
**Level:** Intermediate  
**Task:** Create a server with `ReadHeaderTimeout` and `WriteTimeout` of one second on an ephemeral `127.0.0.1:0` listener. Serve `GET /ping` returning `pong`, make a client request, print status and body, shut down gracefully, and print `shutdown <err>` with `context.WithTimeout`.  
**Expected output:**
```text
200 pong
shutdown <nil>
```

## Part 4: Integration and capstones (26–30)

### 26. Client-server CRUD integration
**Level:** Advanced  
**Task:** Start an `httptest.Server` with `POST /tasks` creating `Task{ID:1, Title:title}` and `GET /tasks/{id}` returning it. Use an HTTP client to POST `learn` and then GET task 1, decode both, and print the two titles separated by a space.  
**Expected output:**
```text
learn learn
```

### 27. Multipart file upload
**Level:** Advanced  
**Task:** Serve `POST /upload` that reads form file `file` with `r.FormFile`, reads it, and writes `received: <contents>`. Build a multipart body with `a.txt` containing `hello`, POST it, and print the response body.  
**Expected output:**
```text
received: hello
```

### 28. Concurrent API fetcher
**Level:** Advanced  
**Task:** Serve paths `/1` through `/4` returning `v<id>`. Fetch all four concurrently with goroutines into an indexed result slice, wait, and print the ordered slice.  
**Expected output:**
```text
[v1 v2 v3 v4]
```

### 29. File-backed JSON notes API
**Level:** Advanced  
**Task:** Back a notes API with a temp JSON file initialized to `[]`. `GET /notes` returns the JSON array; `POST /notes` decodes `{"text"}`, appends to the file, and returns 201. Create `"hi"` via a recorder, then GET, and print create status, get status, and list body.  
**Expected output:**
```text
201 200 [{"text":"hi"}]
```

### 30. Hardened health service capstone
**Level:** Advanced  
**Task:** Serve `GET /health` returning `ok` through middleware that logs `METHOD PATH`, with server read-header/write timeouts. Listen on `127.0.0.1:0`, make a client GET, print status and body, shut down gracefully, and print `stopped`.  
**Expected output:**
```text
GET /health
200 ok
stopped
```
