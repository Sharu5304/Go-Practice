package main

import "fmt"

func factorial(p *int) int {
	fact := 1
	for i := 1; i <= *p; i++ {
		fact = fact * i
	}
	return fact
}

func main() {
	num := 5

	result := factorial(&num)

	fmt.Println("Factorial:", result)

}
