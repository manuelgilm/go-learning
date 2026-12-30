package main

import "fmt"

type Set map[string]bool

func (s Set) Add(k string) {
	s[k] = true
}

func (s Set) Has(k string) bool {
	
	return s[k]
}


func Ex8() {
	fmt.Println("Exercise 8: Methods on a named map type")
	s := make(Set)
	s.Add("go")
	fmt.Println(s.Has("go"), s.Has("x"))
	
}
	
