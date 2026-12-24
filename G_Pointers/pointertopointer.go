package main

import "fmt"

func main() {
	a := 10

	p := &a

	q := &p

	fmt.Println(a)
	fmt.Println(*p)
	fmt.Println(**q)
}
