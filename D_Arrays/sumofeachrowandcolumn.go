package main

import "fmt"

func main() {

	var matrix [3][3]int

	fmt.Println("Enter matrix elements:")

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			fmt.Scan(&matrix[i][j])
		}
	}

	for i := 0; i < 3; i++ {

		sum := 0

		for j := 0; j < 3; j++ {
			sum += matrix[i][j]
		}

		fmt.Println("Row", i+1, "Sum:", sum)
	}

	for j := 0; j < 3; j++ {

		sum := 0

		for i := 0; i < 3; i++ {
			sum += matrix[i][j]
		}

		fmt.Println("Column", j+1, "Sum:", sum)
	}
}
