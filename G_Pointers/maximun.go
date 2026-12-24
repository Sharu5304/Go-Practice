package main

import "fmt"

func maximum(x *int, y *int) int {
	if *x > *y {
		return *x
	} else {
		return *y
	}
}
func main() {
	a := 10
	b := 100

	result := maximum(&a, &b)

	fmt.Println(result)

}
