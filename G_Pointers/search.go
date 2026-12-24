package main

import "fmt"

func search(p *[5]int, key int) {
	found := false
	for i := 0; i < len(*p); i++ {
		if (*p)[i] == key {
			fmt.Println("Element found at position:", i)
			found = true
			break
		}
	}
	if !found {
		fmt.Println("Element not found")
	}
}
func main() {
	arr := [5]int{10, 20, 30, 40, 50}

	search(&arr, 30)

}
