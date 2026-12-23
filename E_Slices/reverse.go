package main

import (
	"fmt"
)

func main() {
	num := []int{10, 20, 30, 40, 50}

	start := 0
	end := len(num) - 1

	for start < end {
		temp := num[start]
		num[start] = num[end]
		num[end] = temp

		start++
		end--
	}
	fmt.Println("Reverse numbers:", num)
}
