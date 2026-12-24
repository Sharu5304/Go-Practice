//Calculate Average Marks of Students

package main

import "fmt"

type Student struct {
	name  string
	marks int
}

func main() {

	students := []Student{
		{"Rahul", 85},
		{"Amit", 90},
		{"Sneha", 95},
		{"Priya", 75},
		{"Rohan", 80},
	}

	total := 0

	for i := 0; i < len(students); i++ {

		total = total + students[i].marks

	}

	average := float64(total) / float64(len(students))

	fmt.Println("Total Marks:", total)
	fmt.Println("Average Marks:", average)
}
