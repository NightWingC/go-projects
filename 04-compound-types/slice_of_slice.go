package main
import (
	"fmt"
)

func sliceOfSlice(){
	x := []string{"A","B","C", "D", "E"}
	y := x[0:2]
	z := x[1:3]
	d := x[1:4]
	// e := x[:]
	e := make([]string, 5)
	copy_e := copy(e, x)
	fmt.Println(x)
	fmt.Println(y)
	fmt.Println(z)
	fmt.Println(d)
	fmt.Println(e, copy_e)

	e[0] = "X"
	fmt.Println(x)
	fmt.Println(e)

}
