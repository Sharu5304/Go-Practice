package main

import "fmt"

func main() {
	numbers := [4]int{10, 20, 30, 40}

	search := 30
	found := false

	for i := 0; i < len(numbers); i++ {
		if numbers[i] == search {
			found = true
			fmt.Println("Number found at index:", i)
			break
		}
	}
	if !found {
		fmt.Println("Not found")
	}

}
