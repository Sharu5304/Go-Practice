//Find Youngest Employee

package main

import "fmt"

type Employee struct {
	id   int
	name string
	age  int
}

func main() {

	employees := []Employee{
		{101, "Rahul", 25},
		{102, "Amit", 22},
		{103, "Sneha", 24},
		{104, "Priya", 21},
		{105, "Rohan", 27},
	}

	youngest := employees[0]

	for i := 0; i < len(employees); i++ {

		if employees[i].age < youngest.age {

			youngest = employees[i]

		}
	}

	fmt.Println("Youngest Employee:")
	fmt.Println("ID:", youngest.id)
	fmt.Println("Name:", youngest.name)
	fmt.Println("Age:", youngest.age)
}
