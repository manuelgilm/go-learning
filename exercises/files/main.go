package main 

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	ex1()
}

func ex1() {
	dname , err := os.MkdirTemp("", "temp")
	if err != nil {
		panic(err)
	}

	fname := filepath.Join(dname, "a.txt")
	err = os.WriteFile(fname, []byte("hello file"), 0644)
	if err != nil {
		panic(err)
	}
	
	text, err := os.ReadFile(fname)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(text))

	defer os.RemoveAll(dname)
}