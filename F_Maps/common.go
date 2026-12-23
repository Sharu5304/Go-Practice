package main

import "fmt"

func main() {

	a := []int{10, 20, 30, 40}
	b := []int{30, 40, 50, 60}

	seen := make(map[int]bool)

	for _, value := range a {
		seen[value] = true
	}

	for _, value := range b {

		if seen[value] {
			fmt.Println("Common:", value)
			delete(seen, value)
		}
	}
}
