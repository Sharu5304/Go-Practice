package main

import "fmt"

func factorial(n int) int {
	fact := 1

	for i := 1; i <= n; i++ {
		fact *= i
	}

	return fact
}

func main() {
	result := factorial(5)
	fmt.Println("Factorial:", result)
}
