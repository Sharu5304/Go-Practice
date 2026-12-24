package main

import "fmt"

func increment(p *int) {
	*p = *p + 10
}

func main() {
	a := 100

	increment(&a)

	fmt.Println(a)
}
