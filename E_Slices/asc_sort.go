package main

import (
	"fmt"
	"sort"
)

func main() {

	num := []int{50, 20, 40, 10, 30}

	sort.Ints(num)

	fmt.Println(num)

}
