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

	primary := 0
	secondary := 0

	for i := 0; i < 3; i++ {
		primary += matrix[i][i]
		secondary += matrix[i][2-i]
	}

	fmt.Println("Primary Diagonal Sum:", primary)

	fmt.Println("Secondary Diagonal Sum:", secondary)
}
