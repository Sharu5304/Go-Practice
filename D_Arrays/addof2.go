package main

import "fmt"

func main() {

	arr1 := [2][2]int{
		{10, 20}, {30, 40},
	}
	arr2 := [2][2]int{
		{50, 60}, {70, 80},
	}

	var result [2][2]int

	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			result[i][j] = arr1[i][j] + arr2[i][j]
		}
	}
	fmt.Println("Additon:")

	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			fmt.Print(result[i][j], " ")

		}
		fmt.Println()
	}

}
