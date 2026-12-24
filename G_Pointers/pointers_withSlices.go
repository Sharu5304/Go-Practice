package main

import "fmt"

func main() {
	arr := []int{10, 20, 30}

	p := &arr

	(*p)[0] = 100

	fmt.Println(arr)

}
