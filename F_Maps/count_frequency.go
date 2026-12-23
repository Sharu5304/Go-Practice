package main

import "fmt"

func main() {

	num := []int{10, 20, 10, 30, 20, 10}

	freq := make(map[int]int)

	for _, value := range num {
		freq[value]++
	}

	for key, value := range freq {
		fmt.Println(key, "=", value)
	}
}
