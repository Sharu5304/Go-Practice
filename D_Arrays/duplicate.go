package main

import "fmt"

func main() {
	arr := [7]int{10, 20, 30, 20, 40, 10, 50}

	fmt.Println("Duplicate Elements:")

	for i := 0; i < len(arr); i++ {
		duplicate := false

		for j := 0; j < i; j++ {
			if arr[i] == arr[j] {
				duplicate = true
				break
			}
		}

		if duplicate {
			continue
		}

		for j := i + 1; j < len(arr); j++ {
			if arr[i] == arr[j] {
				fmt.Println(arr[i])
				break
			}
		}
	}
}
