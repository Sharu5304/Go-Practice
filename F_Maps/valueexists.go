package main

import "fmt"

func main() {
	student := map[string]int{
		"Age":   21,
		"Marks": 90,
	}
	value, exists := student["Age"]
	if exists {
		fmt.Println("Value:", value)
	} else {
		fmt.Println("Key not found")
	}
}
