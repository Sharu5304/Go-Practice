//Rectangle Area and Perimeter

package main

import "fmt"

type Rectangle struct {
	length  float64
	breadth float64
}

func main() {

	var r1 Rectangle

	fmt.Println("Enter Length:")
	fmt.Scan(&r1.length)

	fmt.Println("Enter Breadth:")
	fmt.Scan(&r1.breadth)

	area := r1.length * r1.breadth

	perimeter := 2 * (r1.length + r1.breadth)

	fmt.Println("Area:", area)
	fmt.Println("Perimeter:", perimeter)
}
