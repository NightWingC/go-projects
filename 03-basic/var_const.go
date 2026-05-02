package main

import "fmt"

const appName = "Go course" // app = interno, App = exportable 
const MaxUsers = 1000

func constants() {
	var name string = "Alice"
	last_name := "Smith"

	fmt.Printf("Name: %s %s %T %T\n", name, last_name, name, last_name)
	fmt.Println(appName, MaxUsers)
}
