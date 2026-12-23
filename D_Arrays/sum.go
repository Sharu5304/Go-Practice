package main

import "fmt"

func main() {
	numbers := [5]int{10, 20, 30, 40, 50}

	sum := 0

	for i := 0; i < len(numbers); i++ {
		sum += numbers[i]
	}

	fmt.Println("Sum:", sum)
}
