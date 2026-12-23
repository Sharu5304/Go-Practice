package main

import "fmt"

func main() {
	num := []int{10, 20, 30, 40, 50}

	var search int

	fmt.Println("Enter number to search:")
	fmt.Scan(&search)

	found := false

	for i := 0; i < len(num); i++ {

		if num[i] == search {

			found = true

			fmt.Println("Element found at index:", i)

			break

		}

	}

	if !found {

		fmt.Println("Element not found")

	}
}
