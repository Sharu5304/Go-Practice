package main

import "fmt"

func main() {

	arr := [2][2][2]int{
		{{10, 20}, {20, 30}},
		{{40, 50}, {60, 70}},
	}

	fmt.Println("Original Array:")

	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			for k := 0; k < 2; k++ {
				fmt.Print(arr[i][j][k], " ")
			}
			fmt.Println()
		}
		fmt.Println()
	}
	fmt.Println("Reverse Array:")

	for i := 1; i >= 0; i-- {
		for j := 1; j >= 0; j-- {
			for k := 1; k >= 0; k-- {
				fmt.Print(arr[i][j][k], " ")
			}
			fmt.Println()
		}
		fmt.Println()
	}

}
