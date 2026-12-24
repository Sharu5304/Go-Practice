package main

import "fmt"

type Student struct {
	name string
	m1   int
	m2   int
	m3   int
}

func total(p *Student) int {
	return p.m1 + p.m2 + p.m3
}

func main() {
	s := Student{"Sharvari", 86, 90, 80}

	total := total(&s)

	fmt.Println("Total:", total)
}
