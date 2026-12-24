package main

import "fmt"

func main() {
	a := 10

	p := &a

	fmt.Println("Before:", a)

	*p = 50

	fmt.Println("After:", a)
}
