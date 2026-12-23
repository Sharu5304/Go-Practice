package main

import "fmt"

func main() {
	arr := [2][3]int{
		{50, 20, 40},
		{10, 60, 30},
	}

	for i := 0; i < 2; i++ {
		for j := 0; j < 3; j++ {

			for k := i; k < 2; k++ {
				start := 0

				if k == i {
					start = j + 1
				}

				for l := start; l < 3; l++ {

					if arr[i][j] > arr[k][l] {
						temp := arr[i][j]
						arr[i][j] = arr[k][l]
						arr[k][l] = temp
					}
				}
			}
		}
	}

	fmt.Println("Sorted Matrix:")

	for i := 0; i < 2; i++ {
		for j := 0; j < 3; j++ {
			fmt.Print(arr[i][j], " ")
		}
		fmt.Println()
	}
}
