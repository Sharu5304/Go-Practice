package main

import "fmt"

func main() {
	numbers := []int{10, 20, 30, 40, 50}

	numbers = append(numbers[:3], numbers[4:]...)

	fmt.Println(numbers)

}
