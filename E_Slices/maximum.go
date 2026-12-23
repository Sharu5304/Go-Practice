package main

import "fmt"

func main() {

	num := []int{10, 33, 90, 100}

	max := num[0]

	for i := 0; i < len(num); i++ {
		if num[i] > max {
			max = num[i]
		}
	}
	fmt.Println("Max element:", max)
}
