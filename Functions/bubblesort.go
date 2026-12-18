package main

import "fmt"

// Function for Bubble Sort
func bubbleSort(arr []int) {
	n := len(arr)

	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {

			if arr[j] > arr[j+1] {
				// Swapping elements
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}
}

func main() {
	arr := []int{45, 12, 89, 23, 10}

	fmt.Println("Before Sorting:", arr)

	bubbleSort(arr)

	fmt.Println("After Sorting:", arr)
}
