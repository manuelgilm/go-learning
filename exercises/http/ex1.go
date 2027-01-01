package main 

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"io"
)

func Ex1() {
	fmt.Println("Exercie 1: Basic Get Request")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello"))
	}))
	resp, err := http.Get(srv.URL)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}
	fmt.Println(srv.URL)
	fmt.Printf("%v %s \n", resp.StatusCode, string(body))
}
