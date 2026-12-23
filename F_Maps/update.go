package main

import "fmt"

func main() {
	students := map[string]int{
		"John": 85,
	}
	students["John"] = 90

	fmt.Println("John's Marks:", students["John"])
}
