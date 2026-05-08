package main
import "fmt"

func arrays(){
	// var number_list [3]int
	
	// array literal
	var number_list = [3]int{10,20,30} 
	fmt.Println(number_list)

	number_list[0] = 50
	fmt.Println(number_list)

	// Array literal simplified
	var number_list2 = [...]int{10,20,30,40}
	fmt.Println(len(number_list2)) 

}
