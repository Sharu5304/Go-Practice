package main

import "fmt"

func main() {
	student := map[string]int{
		"Age":   21,
		"Marks": 90,
	}

	for key, value := range student {
		fmt.Println(key, ":", value)
	}
}
