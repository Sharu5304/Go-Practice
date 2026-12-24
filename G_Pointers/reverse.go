package main

import "fmt"

func reverse(p *[5]int) {
	start := 0
	end := len(*p) - 1

	for start < end {
		temp := (*p)[start]
		(*p)[start] = (*p)[end]
		(*p)[end] = temp

		start++
		end--
	}
}

func main() {
	arr := [5]int{10, 20, 30, 40, 50}

	reverse(&arr)

	fmt.Println(arr)
}
