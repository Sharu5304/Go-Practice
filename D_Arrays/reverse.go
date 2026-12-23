package main

import (
	"fmt"
)

func main() {
	numbers := [5]int{10, 20, 30, 40, 50}

	for i := 0; i < len(numbers)/2; i++ {
		temp := numbers[i]
		numbers[i] = numbers[len(numbers)-1-i]
		numbers[len(numbers)-1-i] = temp
	}
	fmt.Println("Reverse order:", numbers)
}
