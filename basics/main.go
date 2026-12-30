package main

import "fmt"

func sequence() func() int {
	i := 0
	return func() int {
		i++
		return i
	}
}
func main() {
	seq := sequence()
	fmt.Println(seq())
	fmt.Println(seq())
	fmt.Println(seq())
	seq1 := sequence()
	fmt.Println(seq1())

}
