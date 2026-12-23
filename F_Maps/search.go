package main

import "fmt"

func main() {

	marks := map[string]int{
		"English": 89,
		"Maths":   90,
		"Science": 88,
	}
	search := "English"
	value, exists := marks[search]

	if exists {
		fmt.Println("Element exists:", value)
	} else {
		fmt.Println("Element not found")
	}
}
