package main

import "fmt"

func check(a int) {
	if a%2 == 0 {
		fmt.Println("Even number")
	} else {
		fmt.Println("Odd number")
	}
}
func main() {
	check(99)
}
