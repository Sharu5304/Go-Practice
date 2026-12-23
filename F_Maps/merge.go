package main

import "fmt"

func main() {

	map1 := map[int]string{
		1: "Apple",
		2: "Banana",
	}

	map2 := map[int]string{
		3: "Mango",
		4: "Orange",
	}

	for key, value := range map2 {
		map1[key] = value
	}

	fmt.Println(map1)
}
