package main

var a,b,c int  // Variables mismo tipo
var name, city string = "Pedro", "CDMX" //
var x, y = 10, 3.14159
var (
	age int  = 30
	isAvtive bool = true
	nickname string = "GoLang"
) 

func multipleVariables() {
	c, d := 10 , 20
	println(c, d)
	full_name, ok := "Go Programming", true
	println(full_name, ok)
	c, d, e := 30, 40, 10
	println(c, d, e)
}
