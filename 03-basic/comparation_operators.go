package main

import "fmt"

func comparationOperators() {
	// ==, !=, <, <=, >, >=
	age := 18
	isVIP := true
	fmt.Println( age >= 18) // true
	fmt.Println(isVIP == true) // true
	fmt.Println(isVIP != true) // false
}
