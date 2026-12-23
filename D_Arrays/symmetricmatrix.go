package main

import "fmt"

func main() {
	matrix := [3][3]int{
		{1, 2, 3},
		{2, 4, 5},
		{3, 5, 6},
	}

	symmetric := true

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {

			if matrix[i][j] != matrix[j][i] {
				symmetric = false
			}
		}
	}

	if symmetric {
		fmt.Println("Symmetric Matrix")
	} else {
		fmt.Println("Not a Symmetric Matrix")
	}
}
