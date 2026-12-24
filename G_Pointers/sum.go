package main

import "fmt"

func sum(a *int, b *int) int {
	return *a + *b
}

func main() {
	x := 30
	y := 60

	result := sum(&x, &y)

	fmt.Println(result)
}
