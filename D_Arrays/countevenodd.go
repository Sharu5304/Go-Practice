package main

import "fmt"

func main() {
	numbers := [6]int{10, 3, 67, 24, 56, 66}

	odd := numbers[0]
	even := 0

	for i := 1; i < len(numbers); i++ {
		if numbers[i]%2 == 0 {
			even++
		} else {
			odd++
		}
	}
	fmt.Println("Even:", even)
	fmt.Println("Odd:", odd)
}
