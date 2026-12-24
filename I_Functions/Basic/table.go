package main

import "fmt"

func table(num int) {
	for i := 1; i <= 10; i++ {
		fmt.Println(num, "*", i, "=", num*i)
	}
}
func main() {
	table(5)
}
