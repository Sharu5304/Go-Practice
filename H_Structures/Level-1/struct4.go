//Circle Area and Circumference

package main

import "fmt"

type Circle struct {
	radius float64
}

func main() {

	var c1 Circle

	fmt.Println("Enter Radius:")
	fmt.Scan(&c1.radius)

	area := 3.14 * c1.radius * c1.radius

	circumference := 2 * 3.14 * c1.radius

	fmt.Println("Area:", area)
	fmt.Println("Circumference:", circumference)
}
