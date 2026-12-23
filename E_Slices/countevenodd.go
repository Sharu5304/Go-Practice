package main

import "fmt"

func main() {

	num := []int{10, 15, 20, 25, 30, 35}

	even := 0
	odd := 0

	for i := 0; i < len(num); i++ {

		if num[i]%2 == 0 {

			even++

		} else {

			odd++

		}

	}

	fmt.Println("Even:", even)
	fmt.Println("Odd:", odd)

}
