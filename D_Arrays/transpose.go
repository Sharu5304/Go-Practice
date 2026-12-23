package main

import "fmt"

func main() {

	var matrix [2][3]int
	var transpose [3][2]int

	fmt.Println("Enter matrix elements:")

	for i := 0; i < 2; i++ {
		for j := 0; j < 3; j++ {
			fmt.Scan(&matrix[i][j])
		}
	}

	for i := 0; i < 2; i++ {
		for j := 0; j < 3; j++ {
			transpose[j][i] = matrix[i][j]
		}
	}

	fmt.Println("Transpose:")

	for i := 0; i < 3; i++ {
		for j := 0; j < 2; j++ {
			fmt.Print(transpose[i][j], " ")
		}
		fmt.Println()
	}
}
