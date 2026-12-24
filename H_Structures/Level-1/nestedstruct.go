package main

import "fmt"

type Student struct {
	name    string
	rollno  int
	address Address
}

type Address struct {
	city  string
	state string
}

func main() {
	s1 := Student{
		name:   "Sharvari",
		rollno: 197,
		address: Address{
			city:  "Pune",
			state: "Maharashtra",
		},
	}
	fmt.Println(s1.name)
}
