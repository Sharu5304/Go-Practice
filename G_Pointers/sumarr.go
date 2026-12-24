package main

import "fmt"

func main() {
	arr := [5]int{10, 20, 30, 40, 50}

	p := &arr
	sum := 0

	for i := 0; i < len(arr); i++ {
		sum = sum + (*p)[i]

	}
	fmt.Println(sum)
}
