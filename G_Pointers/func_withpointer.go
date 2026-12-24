package main

import "fmt"

func change(num *int) {
	*num = 100
}

func main() {
	a := 10

	change(&a)

	fmt.Println(a)

}
