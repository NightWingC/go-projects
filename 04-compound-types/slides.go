package main
import (
	"fmt"
	"slices"
)

func slides(){
	// Slide literal
	var my_slice = []int{1,2,3}
	fmt.Println(my_slice)

	my_slice[1] = 20
	fmt.Println(my_slice)
	fmt.Println(my_slice[1])

	// Slide
	var zero_slice []int
	// var other_slide []int
	fmt.Println(zero_slice == nil)
	// fmt.Println(zero_slice == other_slide) // No son iguales porque son diferentes referencias en memoria

	x := []int{1,2,3,4,5}
	y := []int{1,2,3,4,5}
	z := []int{1,2,3,4,5,6}

	// s:= []string{"A","B","C"}

	fmt.Println(slices.Equal(x,y))
	fmt.Println(slices.Equal(x,z))
	// fmt.Println(slices.Equal(x,s)) // No compila


}
