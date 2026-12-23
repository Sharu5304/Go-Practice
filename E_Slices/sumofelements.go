package main

import "fmt"

func main() {

	num := []int{10, 20, 30}

	sum := 0

	for i := 0; i < len(num); i++ {
		sum += num[i]
	}
	fmt.Println("Sum:", sum)
}
