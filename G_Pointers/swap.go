package main

import "fmt"

func swap(p *int, q *int) {
	temp := *p
	*p = *q
	*q = temp

}

func main() {
	a := 10
	b := 20

	fmt.Println("Before Swapping:")
	fmt.Println("A:", a)
	fmt.Println("B:", b)

	swap(&a, &b)

	fmt.Println("After Swapping:")
	fmt.Println("A:", a)
	fmt.Println("B:", b)

}
