//Create a Student Structure and Display Details

package main

import "fmt"

type Student struct {
	name   string
	rollno int
	age    int
	marks  int
}

func main() {
	var s1 Student

	fmt.Println("Enter Student name:")
	fmt.Scan(&s1.name)

	fmt.Println("Enter roll number:")
	fmt.Scan(&s1.rollno)

	fmt.Println("Enter age:")
	fmt.Scan(&s1.age)

	fmt.Println("Enter marks:")
	fmt.Scan(&s1.marks)

	fmt.Println("\nStudent Details")

	fmt.Println("Name:", s1.name)
	fmt.Println("Roll No:", s1.rollno)
	fmt.Println("Age:", s1.age)
	fmt.Println("Marks:", s1.marks)
}
