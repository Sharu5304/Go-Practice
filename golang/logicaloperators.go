package main

import "fmt"

func main() {
	a := 10
	b := 5

	fmt.Println("AND:", a > 5 && b < 10)
	fmt.Println("OR:", a < 5 || b < 10)
	fmt.Println("NOT:", !(a > 5))
}
