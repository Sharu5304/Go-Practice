package main

import "fmt"

func main() {
	numbers := [5]int{10, 90, 30, 40, 5}

	for i := 0; i < len(numbers); i++ {
		for j := 0; j < len(numbers)-1-i; j++ {
			if numbers[j] > numbers[j+1] {
				temp := numbers[j]
				numbers[j] = numbers[j+1]
				numbers[j+1] = temp
			}
		}
	}
	fmt.Println("Ascending order:", numbers)
}
