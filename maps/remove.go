package main

import "fmt"

func main() {
	student := map[string]int{
		"Age":   21,
		"Marks": 90,
	}

	delete(student, "Age")

	fmt.Println(student)
}
