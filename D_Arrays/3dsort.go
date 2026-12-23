package main

import "fmt"

func main() {
	arr := [2][2][3]int{
		{
			{50, 20, 40},
			{10, 60, 30},
		},
		{
			{90, 70, 80},
			{120, 100, 110},
		},
	}

	var temp [12]int
	index := 0

	// Copy 3D array into 1D array
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			for k := 0; k < 3; k++ {
				temp[index] = arr[i][j][k]
				index++
			}
		}
	}

	// Sort using temp array
	for i := 0; i < 12; i++ {
		for j := i + 1; j < 12; j++ {

			if temp[i] > temp[j] {
				t := temp[i]
				temp[i] = temp[j]
				temp[j] = t
			}
		}
	}

	// Copy sorted values back
	index = 0

	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			for k := 0; k < 3; k++ {
				arr[i][j][k] = temp[index]
				index++
			}
		}
	}

	// Print array
	for i := 0; i < 2; i++ {
		fmt.Println("Matrix:", i+1)

		for j := 0; j < 2; j++ {
			for k := 0; k < 3; k++ {
				fmt.Print(arr[i][j][k], " ")
			}
			fmt.Println()
		}
	}
}
