package main

import "fmt"

func main() {

	var arr [2][2][2]int

	fmt.Println("Enter array elements:")

	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			for k := 0; k < 2; k++ {
				fmt.Scan(&arr[i][j][k])
			}
		}
	}

	sum := 0

	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			for k := 0; k < 2; k++ {
				sum += arr[i][j][k]
			}
		}
	}

	fmt.Println("Sum:", sum)
}
