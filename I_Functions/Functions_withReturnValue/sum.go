package main

import "fmt"

func sum(n int) int {
	total := 0

	for i := 1; i <= n; i++ {
		total += i
	}

	return total
}

func main() {
	fmt.Println(sum(5))
}
