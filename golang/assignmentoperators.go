package main

import "fmt"

func main() {
	a := 10

	a += 5
	fmt.Println("After Addition:", a)

	a -= 3
	fmt.Println("After Subtraction:", a)

	a *= 2
	fmt.Println("After Multiplication:", a)

	a /= 4
	fmt.Println("After Division:", a)

	a %= 3
	fmt.Println("After Modulus:", a)
}
