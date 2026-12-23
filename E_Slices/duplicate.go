package main

import "fmt"

func main() {

	arr := []int{10, 20, 33, 40, 20}

	for i := 0; i < len(arr); i++ {
		for j := i + 1; j < len(arr); j++ {
			if arr[i] == arr[j] {
				fmt.Println("Duplicate numbers:", arr[i])
			}
		}
	}

}
