//Check Student Pass or Fail

package main

import "fmt"

type Student struct {
	name  string
	marks int
}

func main() {

	var s1 Student

	fmt.Println("Enter Student Name:")
	fmt.Scan(&s1.name)

	fmt.Println("Enter Marks:")
	fmt.Scan(&s1.marks)

	if s1.marks >= 40 {

		fmt.Println(s1.name, "is Passed")

	} else {

		fmt.Println(s1.name, "is Failed")

	}
}
