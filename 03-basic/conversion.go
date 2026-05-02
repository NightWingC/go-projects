package main

import "fmt"

func getConversion() {
	var num1 int = 10
	var num2 float64 = 3.5

	// total := num1 + int(num2)
	total := float64(num1) + num2
	fmt.Printf("Total: %v \n", total)
}
