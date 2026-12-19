package main 

import (
	"fmt"
	"os"
	"path/filepath"
	"errors"
)

func main() {
	ex1()
	ex2()
}

func ex1() {
	fmt.Println("Exercise 1: Write and read a text file")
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

func ex2() {
	fmt.Println("Exercise 2: Missing file error")
	dname, err := os.MkdirTemp("", "temp")
	if err != nil {
		panic(err)
	}
	// non existing file
	fname:= filepath.Join(dname, "nonexisting.txt")
	_, err = os.ReadFile(fname)
	if err != nil {
		fmt.Println(errors.Is(err, os.ErrNotExist))
	}
}
