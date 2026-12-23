package main

import "fmt"

func main() {

	num := []int{10, 50, 20, 80, 30}

	largest := num[0]

	second := num[0]

	for i := 1; i < len(num); i++ {

		if num[i] > largest {

			second = largest

			largest = num[i]

		} else if num[i] > second && num[i] != largest {

			second = num[i]

		}

	}

	fmt.Println("Largest:", largest)

	fmt.Println("Second Largest:", second)

}
