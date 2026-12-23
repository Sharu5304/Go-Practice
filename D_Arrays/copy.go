package main

import "fmt"

func main() {

	arr1 := [5]int{20, 40, 20, 10, 35}

	var arr2 [5]int

	for i := 0; i < len(arr1); i++ {
		arr2[i] = arr1[i]
	}

	fmt.Println("Original array:", arr1)
	fmt.Println("Copied array:", arr2)
}
