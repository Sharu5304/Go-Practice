//Find Student with Maximum Marks

package main

import "fmt"

type Student struct {
	name  string
	marks int
}

func main() {
	students := []Student{
		{"Rahul", 88},
		{"Sharvari", 99},
		{"Amit", 90},
		{"Sneha", 95},
		{"Priya", 75},
		{"Rohan", 80},
	}
	max := students[0]

	for i := 0; i < len(students); i++ {
		if students[i].marks > max.marks {
			max = students[i]
		}
	}

	fmt.Println("Topper Name:", max.name)
	fmt.Println("Highest Marks:", max.marks)
}
