package main

import "fmt"

func find(a, b int) (int, int) {
	max := a
	min := a

	if b > max {
		max = b
	}

	if b < min {
		min = b
	}

	return max, min
}

func main() {
	max, min := find(50, 20)

	fmt.Println("Maximum:", max)
	fmt.Println("Minimum:", min)
}
