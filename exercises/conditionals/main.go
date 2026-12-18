package main 

import "fmt"
func main() {
	// defining variables
	var var1 string;
	var var2 string;

	var1 = "hello"
	var2 = "goodbye"
	// Always true
	if var1 == "hello" {
		fmt.Println("This is a hello")
	}
	if var2 == "goodbye" {
		fmt.Println("This is a GoodBye")
	}

	// always false
	if var1 == "gfe" {
		fmt.Println("It does not get here")
	}
	// denying (always true)
	if var2 != "sdfsd" {
		fmt.Println("it does get here because the condition is always true")
	}

	// and &&
	if var1 == "hello" && var2 == "234523" {
		fmt.Println("It does not get here")
	} else {
		fmt.Printf("It does get here because '%s' != 234523 \n", var2)
	}
	// or ||
	if var2 == "h4534" || var1 == "goodbye" {
		fmt.Printf("It does get here because at least '%s' == 'goodbye' \n")
	}

// it works very similar to Python. Change and for && and or for ||
}
