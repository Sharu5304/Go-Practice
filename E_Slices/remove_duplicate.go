package main

import "fmt"

func main() {

	arr := []int{10, 33, 40, 50, 10, 40}
	result := []int{}

	for i := 0; i < len(arr); i++ {
		found := false
		for j := 0; j < len(result); j++ {
			if arr[i] == result[j] {
				found = true
				break
			}
		}

		if !found {
			result = append(result, arr[i])
		}
	}
	fmt.Println("Original:", arr)

	fmt.Println("Without duplicates:", result)

}
