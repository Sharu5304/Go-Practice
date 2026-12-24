package main

import "fmt"

func rectangle(l, b int) (int, int) {
	area := l * b
	perimeter := 2 * (l + b)

	return area, perimeter
}

func main() {
	a, p := rectangle(10, 5)

	fmt.Println("Area:", a)
	fmt.Println("Perimeter:", p)
}
