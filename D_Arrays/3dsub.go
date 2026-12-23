package main

import "fmt"

func main() {

	a := [2][2][2]int{
		{{10, 20}, {30, 40}},
		{{50, 60}, {70, 80}},
	}

	b := [2][2][2]int{
		{{1, 2}, {3, 4}},
		{{5, 6}, {7, 8}},
	}

	var c [2][2][2]int

	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			for k := 0; k < 2; k++ {
				c[i][j][k] = a[i][j][k] - b[i][j][k]
			}
		}
	}

	for i := 0; i < 2; i++ {
		fmt.Println("Matrix:", i+1)

		for j := 0; j < 2; j++ {
			for k := 0; k < 2; k++ {
				fmt.Print(c[i][j][k], " ")
			}
			fmt.Println()
		}
	}
}
