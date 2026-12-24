package main

import "fmt"

func isPalindrome(n int) bool {
	original := n
	rev := 0

	for n > 0 {
		digit := n % 10
		rev = rev*10 + digit
		n /= 10
	}

	return original == rev
}

func main() {
	fmt.Println(isPalindrome(121))
}
