package main

import "fmt"

func main() {
	a := 5
	b := 3

	fmt.Println("AND:", a&b)
	fmt.Println("OR:", a|b)
	fmt.Println("XOR:", a^b)
	fmt.Println("Left Shift:", a<<1)
	fmt.Println("Right Shift:", a>>1)
	fmt.Println("AND NOT:", a&^b)
}
