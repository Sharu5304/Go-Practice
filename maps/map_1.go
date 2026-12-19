package main

import "fmt"

func main() {
	marks := map[string]int{
		"Maths":   85,
		"English": 90,
		"Science": 78,
	}
	fmt.Println("Math Marks:", marks["Maths"])
	fmt.Println("Science Marks:", marks["Science"])
	fmt.Println("English Marks:", marks["English"])
}
