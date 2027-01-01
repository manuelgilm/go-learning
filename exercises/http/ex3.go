package main 

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"io"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func handlerFuncEx3(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "q=%v limit=%v \n", r.URL.Query().Get("q"), r.URL.Query().Get("limit"))

}
func Ex3() {
	fmt.Println("Exercise 3: Query parameters")
	srv := httptest.NewServer(http.HandlerFunc(handlerFuncEx3))
	defer srv.Close()
	params := url.Values{}
	params.Set("q", "go")
	params.Set("limit", "2")
	
	resp, err := http.Get(srv.URL + "?" + params.Encode())
	check(err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	check(err)
	fmt.Println(string(body))
	
}
