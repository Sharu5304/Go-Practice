package main

import "fmt"

func main() {
	numbers := []int{10, 20, 30, 40, 50}

	index := 2

	numbers = append(numbers[:index], numbers[index+1:]...)

	fmt.Println(numbers)

}
