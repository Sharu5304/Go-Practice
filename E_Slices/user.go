package main

import "fmt"

func main() {

	var n int

	fmt.Println("Enter number of elements:")
	fmt.Scan(&n)

	num := make([]int, n)

	fmt.Println("Enter Elements:")

	for i := 0; i < n; i++ {
		fmt.Scan(&num[i])
	}
	fmt.Print("Elements are:", num)
}
