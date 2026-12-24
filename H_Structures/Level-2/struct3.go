//Search Student by name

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

	search := "Sneha"

	found := false

	for i := 0; i < len(students); i++ {

		if students[i].name == search {

			fmt.Println("Student Found!")
			fmt.Println("Name:", students[i].name)
			fmt.Println("Marks:", students[i].marks)

			found = true

			break
		}
	}

	if found == false {

		fmt.Println("Student Not Found")

	}
}
