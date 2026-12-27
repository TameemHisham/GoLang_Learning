package main

import "fmt"

func main() {
	i := 1
	for i <= 3 { // while loop
		fmt.Println(i)
		i += 1
	}
	for j := 0; j < 3; j++ { // for loop
		fmt.Println(j)
	}
	for i := range 3 { // for range loop
		fmt.Println("range: ", i)
	}
	for { // repeat until
		fmt.Println("Infinite loop")
		break
	}
	for n := range 6 {
		if n%2 == 0 {
			continue
		}
		fmt.Println(n)
	}
}
