package main

import "fmt"

func vals() (int, int) {
	return 3, 2
}

func main() {
	a, _ := vals()
	_, b := vals()
	fmt.Println(a, b)
}
