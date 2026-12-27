package main

import "fmt"


func main() {
	var a = "Initial"
	fmt.Println(a)

	var b,c int= 1,2 
	fmt.Println(b, c)

	a = "Tameem"
	fmt.Println(a)
	// a = 23 error for type conversion
	// fmt.Println(a)

	var e int // 0 is the def
	fmt.Println(e)
	e = 1
	fmt.Println(e)

	f := "Apple"
	fmt.Println(f)

}