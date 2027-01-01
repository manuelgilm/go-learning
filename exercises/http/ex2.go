package main 

import (
	"fmt"
	"net/http/httptest"
	"net/http"
	"encoding/json"
	"io"
)

type TestContent struct {
	Name	string 	`json="name"`
	Stars	int	`json="stars"`
	
}

func handlerFunc(w http.ResponseWriter, r *http.Request) {
	var content TestContent = TestContent{"go", 10}
	b, err := json.Marshal(content)
	if err != nil {
		panic(err)
	}
	w.Write(b)
}

func Ex2() {
	fmt.Println("Exercise 2: Decode a JSON response")
	srv := httptest.NewServer(http.HandlerFunc(handlerFunc))
	
	resp, err := http.Get(srv.URL)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}
	var myResp TestContent
	err = json.Unmarshal(body, &myResp)
	if err != nil {
		panic(err)
	}
	fmt.Println(myResp)
}
