package main

import "fmt"

func main() {

	num := []int{10, 20, 10, 30, 20, 40}

	seen := make(map[int]bool)

	result := []int{}

	for _, value := range num {

		if !seen[value] {

			result = append(result, value)

			seen[value] = true
		}
	}

	fmt.Println(result)
}
