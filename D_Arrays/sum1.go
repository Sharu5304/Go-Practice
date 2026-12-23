package main

import "fmt"

func main() {

	var matrix [3][3]int

	fmt.Println("Enter elements:")

	sum := 0

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			fmt.Scan(&matrix[i][j])
			sum += matrix[i][j]
		}
	}

	fmt.Println("Sum of matrix", sum)
}
