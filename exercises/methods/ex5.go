package main

import "fmt"

type Account struct {
	Balance int
}

func (a *Account) Deposit(n int) {
	a.Balance = a.Balance + n
}
func Ex5() {
	fmt.Println("Exercise 5: Deposit with pointer receiver")
	var ac Account
	ac.Deposit(50)
	fmt.Println(ac.Balance)
	
}
