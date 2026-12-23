package main

import "fmt"

func main() {

	a := []int{10, 20, 30, 40, 50}
	b := []int{10, 20, 30, 40, 50}

	equal := true

	if len(a) != len(b) {
		equal = false
	} else {
		for i := 0; i < len(a); i++ {
			if a[i] != b[i] {
				equal = false
			}
		}
		if equal {
			fmt.Println("Slices are equal")
		} else {
			fmt.Println("Slices are not equal")
		}
	}
}
