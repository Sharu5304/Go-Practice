package main

import "fmt"

func main() {
	arr := [5]int{10, 20, 30, 40, 50}

	p := &arr

	fmt.Println((*p)[0])
	fmt.Println((*p)[1])
	fmt.Println((*p)[2])
	fmt.Println((*p)[3])
	fmt.Println((*p)[4])
}
