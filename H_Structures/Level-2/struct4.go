//Count Failed and Passed Students

package main

import "fmt"

type Student struct {
	name  string
	marks int
}

func main() {
	students := []Student{
		{"Rahul", 85},
		{"Amit", 30},
		{"Sneha", 95},
		{"Priya", 25},
		{"Rohan", 60},
	}

	pass := 0
	fail := 0

	for i := 0; i < len(students); i++ {

		if students[i].marks >= 40 {

			pass++

		} else {

			fail++

		}
	}

	fmt.Println("Passed Students:", pass)
	fmt.Println("Failed Students:", fail)
}
