package main

import "fmt"

func main() {
	// _T_ Arrays
	var arr [5]int
	fmt.Println(arr)      // def: [0 0 0 0 0]
	fmt.Println(len(arr)) // def: 5
	arr[3] = 32
	arr[1] = 10
	fmt.Println(arr) // val: [0 10 0 32 0]

	// b := [5]int{1, 2, 3, 4, 5}
	// b := [...]int{1, 2, 3, 4, 5}
	// fmt.Println(b)
	b := [...]int{100, 3: 400, 500} // insert into index 3
	fmt.Println("idx:", b)
	var twoD [2][3]int
	for i := range 2 {
		for j := range 3 {
			twoD[i][j] = i + j
		}
	}
	fmt.Println("2d: ", twoD)
	twoD = [2][3]int{
		{1, 2, 3},
		{1, 2, 3},
	}
	fmt.Println("2d: ", twoD)
}
