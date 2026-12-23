package main

import "fmt"

func main() {
	numbers := [5]int{10, 20, 30, 40, 50}

	largest := numbers[0]

	for i := 1; i < len(numbers); i++ {
		if numbers[i] > largest {
			largest = numbers[i]
		}
	}
	fmt.Println("Largest:", largest)
}
