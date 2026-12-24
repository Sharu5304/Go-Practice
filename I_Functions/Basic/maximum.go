package main

import "fmt"

func max(a int, b int) {
	if a > b {
		fmt.Println("A is greater than b")
	} else {
		fmt.Println("B is greater than A")
	}
}

func main() {
	max(30, 60)
}
